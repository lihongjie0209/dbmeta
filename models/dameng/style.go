package dameng

import (
	"strconv"
	"strings"

	"github.com/xo/dbmeta"
	"github.com/xo/dbmeta/dump"
)

func parseType(text string) (dump.Type, error) {
	s, err := dump.ParseSpec(text)
	if err != nil {
		return dump.Type{}, err
	}
	switch s.Name {
	case "tinyint":
		return dump.Type{Kind: dump.Integer, Bits: 8}, nil
	case "smallint":
		return dump.Type{Kind: dump.Integer, Bits: 16}, nil
	case "int", "integer":
		return dump.Type{Kind: dump.Integer, Bits: 32}, nil
	case "bigint":
		return dump.Type{Kind: dump.Integer, Bits: 64}, nil
	case "bit", "boolean":
		return dump.Type{Kind: dump.Boolean}, nil
	case "real":
		return dump.Type{Kind: dump.Float, Bits: 32}, nil
	case "float":
		bits := 64
		if len(s.Args) > 0 && s.Args[0] <= 24 {
			bits = 32
		}
		return dump.Type{Kind: dump.Float, Bits: bits}, nil
	case "double", "double precision":
		return dump.Type{Kind: dump.Float, Bits: 64}, nil
	case "date":
		return dump.Type{Kind: dump.Date}, nil
	case "time":
		return dump.Type{Kind: dump.TimeOfDay}, nil
	case "datetime":
		return dump.Type{Kind: dump.LocalTimestamp, Precision: 6}, nil
	case "text", "clob":
		return dump.Type{Kind: dump.String}, nil
	case "blob", "image":
		return dump.Type{Kind: dump.Binary}, nil
	case "varbinary", "binary":
		t := dump.Type{Kind: dump.Binary}
		if len(s.Args) > 0 {
			t.Length = s.Args[0]
		}
		return t, nil
	case "decimal", "dec", "numeric":
		t := dump.Type{Kind: dump.Decimal}
		if len(s.Args) > 0 {
			t.Precision = s.Args[0]
		}
		if len(s.Args) > 1 {
			t.Scale = s.Args[1]
		}
		return t, nil
	}
	return dump.ParseType(dbmeta.Oracle, text)
}

func renderType(t dump.Type) (dump.Rendering, error) {
	switch t.Kind {
	case dump.Boolean:
		return dump.Rendering{SQL: "BIT"}, nil
	case dump.Integer:
		name := "INTEGER"
		if t.Bits == 8 {
			name = "TINYINT"
		}
		if t.Bits == 16 {
			name = "SMALLINT"
		}
		if t.Bits == 64 {
			name = "BIGINT"
		}
		return dump.Rendering{SQL: name}, nil
	case dump.Float:
		name := "DOUBLE"
		if t.Bits == 32 {
			name = "REAL"
		}
		return dump.Rendering{SQL: name}, nil
	case dump.Date:
		return dump.Rendering{SQL: "DATE"}, nil
	case dump.TimeOfDay:
		return dump.Rendering{SQL: "TIME"}, nil
	}
	return dump.RenderType(dbmeta.Oracle, t)
}

func column(c dump.Column, typeSQL string, q, lit func(string) string) string {
	var b strings.Builder
	b.WriteString(q(c.Name) + " " + typeSQL)
	if c.Identity != "" {
		seed, step := c.IdentityStart, c.IdentityIncrement
		if seed == "" {
			seed = "1"
		}
		if step == "" {
			step = "1"
		}
		b.WriteString(" IDENTITY(" + seed + "," + step + ")")
	}
	if c.Generated != "" && c.Default != nil {
		b.WriteString(" GENERATED ALWAYS AS (" + *c.Default + ") VIRTUAL")
	} else if c.Default != nil && c.Identity == "" {
		v := *c.Default
		if c.DefaultLiteral {
			v = lit(v)
		}
		b.WriteString(" DEFAULT " + v)
	}
	if !c.Nullable {
		b.WriteString(" NOT NULL")
	}
	return b.String()
}

// constraintName leaves native generated names for the server to assign.
func constraintName(name string) string {
	if digits, ok := strings.CutPrefix(name, "CONS"); ok {
		id, err := strconv.ParseInt(digits, 10, 64)
		if err == nil && id >= 134217728 && id <= 150994943 {
			return ""
		}
	}
	return name
}
