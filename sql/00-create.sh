#!/bin/bash

DB_NAME="devopseshop"
DB_USER="development"
DB_PASS="development"

echo "creating role"
create_user_result=$(sudo -u postgres psql -v ON_ERROR_STOP=1 -c "CREATE ROLE ${DB_USER} WITH LOGIN PASSWORD '${DB_PASS}';" 2>&1)

if echo $create_user_result | grep -q "CREATE ROLE" ;
then
	echo "	role created"
fi

if echo $create_user_result | grep -q "already" ;
then
	echo "	role already exists"
fi

echo "creating database"
create_db_result=$(sudo -u postgres psql -v ON_ERROR_STOP=1 -c "CREATE DATABASE ${DB_NAME} OWNER ${DB_USER};" 2>&1)
if echo $create_db_result | grep -q "CREATE DATABASE";
then
	echo "	database created"
fi

if echo $create_db_result | grep -q "already";
then
	echo "	database already exists"
fi

echo "testing database"
create_table_result=$(PGPASSWORD="${DB_PASS}" psql -h 127.0.0.1 -U "${DB_USER}" -d "${DB_NAME}" -c "CREATE TABLE test_table_for_testing(id int); DROP TABLE test_table_for_testing;")

if echo $create_table_result | grep -q "DROP TABLE";
then
	echo "	user and database works as intended"
	echo "	successfully created and dropped table"
fi

