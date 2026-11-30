#!/bin/bash

DB_NAME="devopseshop"
DB_USER="development"
DB_PASS="development"

command="INSERT INTO products(name, amount) VALUES ('procesor', 128);"
PGPASSWORD="${DB_PASS}" psql -h 127.0.0.1 -U "${DB_USER}" -d "${DB_NAME}" -c "$command"

command="INSERT INTO products(name, amount) VALUES ('fillament', 2000);"
PGPASSWORD="${DB_PASS}" psql -h 127.0.0.1 -U "${DB_USER}" -d "${DB_NAME}" -c "$command"

command="INSERT INTO products(name, amount) VALUES ('grafická karta', 2);"
PGPASSWORD="${DB_PASS}" psql -h 127.0.0.1 -U "${DB_USER}" -d "${DB_NAME}" -c "$command"

command="INSERT INTO products(name, amount) VALUES ('laptop', 500);"
PGPASSWORD="${DB_PASS}" psql -h 127.0.0.1 -U "${DB_USER}" -d "${DB_NAME}" -c "$command"
