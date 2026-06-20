package models

type Species struct {
	ID             int64   `json:"id"`
	CommonName     string  `json:"common_name"`
	ScientificName *string `json:"scientific_name"`
	Category       *string `json:"category"`
	Notes          *string `json:"notes"`
}

type Tree struct {
	ID             int64   `json:"id"`
	CommonName     string  `json:"common_name"`
	ScientificName *string `json:"scientific_name"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	Access         string  `json:"access"`
	Status         string  `json:"status"`
	Description    *string `json:"description"`
}

type NearbyTree struct {
	Tree
	DistanceM float64 `json:"distance_m"`
}

type CreateTreeRequest struct {
	CommonName     string  `json:"common_name"`
	ScientificName *string `json:"scientific_name"`
	SpeciesID      *int64  `json:"species_id"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	Access         string  `json:"access"`
	Description    *string `json:"description"`
}
