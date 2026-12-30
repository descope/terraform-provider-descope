package schema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseSourcesReadsEveryModel(t *testing.T) {
	require.NotEmpty(t, ParseSources("../../../internal/models").Files)
}
