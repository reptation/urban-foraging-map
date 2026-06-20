package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/reptation/urban-foraging-map/backend/internal/models"
)

type Server struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Server {
	return &Server{db: db}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	r.Get("/health", s.health)
	r.Get("/api/species", s.listSpecies)
	r.Get("/api/trees", s.listTrees)
	r.Get("/api/trees/near", s.listNearbyTrees)
	r.Post("/api/trees", s.createTree)

	return r
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) listSpecies(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), `
		SELECT id, common_name, scientific_name, category, notes
		FROM species
		ORDER BY common_name, id
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	species, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Species])
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, species)
}

func (s *Server) listTrees(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), `
		SELECT id, common_name, scientific_name, latitude, longitude, access::text, status::text, description
		FROM trees
		ORDER BY id
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	trees, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Tree])
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, trees)
}

func (s *Server) listNearbyTrees(w http.ResponseWriter, r *http.Request) {
	lat, err := parseFloatQuery(r, "lat")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	lng, err := parseFloatQuery(r, "lng")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	radiusM, err := parseFloatQuery(r, "radius_m")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := validateLatLng(lat, lng); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if radiusM <= 0 {
		writeError(w, http.StatusBadRequest, errors.New("radius_m must be greater than 0"))
		return
	}

	rows, err := s.db.Query(r.Context(), `
		WITH origin AS (
			SELECT ST_SetSRID(ST_MakePoint($2, $1), 4326)::geography AS geom
		)
		SELECT
			t.id,
			t.common_name,
			t.scientific_name,
			t.latitude,
			t.longitude,
			t.access::text,
			t.status::text,
			t.description,
			ST_Distance(t.geom, origin.geom) AS distance_m
		FROM trees t, origin
		WHERE ST_DWithin(t.geom, origin.geom, $3)
		ORDER BY distance_m, t.id
	`, lat, lng, radiusM)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	trees, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.NearbyTree])
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, trees)
}

func (s *Server) createTree(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTreeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid JSON body"))
		return
	}

	req.CommonName = strings.TrimSpace(req.CommonName)
	req.Access = strings.TrimSpace(req.Access)
	if req.Access == "" {
		req.Access = "unknown"
	}

	if req.CommonName == "" {
		writeError(w, http.StatusBadRequest, errors.New("common_name is required"))
		return
	}
	if err := validateLatLng(req.Latitude, req.Longitude); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if !validAccess(req.Access) {
		writeError(w, http.StatusBadRequest, errors.New("access must be public, private, permission_required, or unknown"))
		return
	}

	var tree models.Tree
	err := s.db.QueryRow(r.Context(), `
		INSERT INTO trees (
			species_id,
			common_name,
			scientific_name,
			latitude,
			longitude,
			access,
			status,
			description
		)
		VALUES ($1, $2, $3, $4, $5, $6::access_type, 'pending'::tree_status, $7)
		RETURNING id, common_name, scientific_name, latitude, longitude, access::text, status::text, description
	`,
		req.SpeciesID,
		req.CommonName,
		req.ScientificName,
		req.Latitude,
		req.Longitude,
		req.Access,
		req.Description,
	).Scan(
		&tree.ID,
		&tree.CommonName,
		&tree.ScientificName,
		&tree.Latitude,
		&tree.Longitude,
		&tree.Access,
		&tree.Status,
		&tree.Description,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusCreated, tree)
}

func parseFloatQuery(r *http.Request, name string) (float64, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return 0, fmt.Errorf("%s is required", name)
	}

	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", name)
	}

	return value, nil
}

func validateLatLng(lat, lng float64) error {
	if lat < -90 || lat > 90 {
		return errors.New("latitude must be between -90 and 90")
	}
	if lng < -180 || lng > 180 {
		return errors.New("longitude must be between -180 and 180")
	}
	return nil
}

func validAccess(access string) bool {
	switch access {
	case "public", "private", "permission_required", "unknown":
		return true
	default:
		return false
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
