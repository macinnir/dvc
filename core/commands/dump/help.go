package dump

import "fmt"

func Help() {
	fmt.Println(`
	dumps Prints SQL insert statements for the database 

		Default behavior (no arguments) is to dump all schemas and tables

		Options:
			-t, --table <table_name>       Specify the table to dump
			-s, --schema <schema_name>     Specify the schema to dump
			-d, --dataonly                 Dump only the data
			-c, --schemaonly               Dump only the schema
	`)
}
