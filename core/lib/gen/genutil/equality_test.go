package genutil

import (
	"testing"

	"github.com/macinnir/dvc/core/lib/schema"
	"github.com/stretchr/testify/assert"
)

func TestColumnEquality(t *testing.T) {
	assert.Equal(t, "models.Asset_Column_Preview_Equal(preview)",
		ColumnEquality("Asset", &schema.Column{Name: "Preview", DataType: "mediumblob", IsNullable: true}))
	assert.Equal(t, "query.EQ(models.Asset_Column_Name, name)",
		ColumnEquality("Asset", &schema.Column{Name: "Name", DataType: "varchar"}))
}
