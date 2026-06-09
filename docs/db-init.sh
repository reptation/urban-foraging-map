#!/bin/bash
# Bash script illustrating initial DB setup
sudo apt install -y \
    postgresql \
    postgresql-contrib \
    postgis \
    postgresql-18-postgis-3

psql --version
sudo -u postgres createdb foraging_map
sudo -u postgres psql foraging_map
sudo -u postgres psql -d foraging_map -f db/schema.sql
