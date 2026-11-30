#!/bin/bash

DB_NAME="devopseshop"
DB_USER="development"
DB_PASS="development"

command="CREATE TABLE products(productID INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name VARCHAR(128) NOT NULL, amount INT NOT NULL DEFAULT 0);"

PGPASSWORD="${DB_PASS}" psql -h 127.0.0.1 -U "${DB_USER}" -d "${DB_NAME}" -c "$command"
