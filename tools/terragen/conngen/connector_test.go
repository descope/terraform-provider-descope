package conngen

import "testing"

func TestPrepareDropsCreateOnlyInitial(t *testing.T) {
	c := &Connector{ID: "test", Fields: []*Field{
		{Name: "newApi", Type: FieldTypeBool, Initial: true, CreateOnly: true},
		{Name: "other", Type: FieldTypeBool, Initial: true},
	}}
	c.Prepare()
	if got := c.Fields[0].AttributeType(); got != "boolattr.Default(false)" {
		t.Fatalf("create-only initial became a schema default: %s", got)
	}
	if got := c.Fields[1].AttributeType(); got != "boolattr.Default(true)" {
		t.Fatalf("regular initial lost its schema default: %s", got)
	}
}
