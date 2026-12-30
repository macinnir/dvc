package genutil

import "github.com/macinnir/dvc/core/lib/schema"

// ColumnEquality builds the equality expression used by DAL and repository
// filters. goquery uses fmt.Sprint on values, which prints a byte slice as
// a list of numbers instead of a MySQL binary literal.
func ColumnEquality(tableName string, column *schema.Column) string {
	name := "models." + tableName + "_Column_" + column.Name
	arg := ToArgName(column.Name)
	if schema.DataTypeToGoTypeString(column) == "[]byte" {
		return name + "_Equal(" + arg + ")"
	}
	return "query.EQ(" + name + ", " + arg + ")"
}
