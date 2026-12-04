package di

import (
	"bytes"
	"fmt"
	"strconv"
)

func renderConfigLoader(body *bytes.Buffer, config *Config, imports *importSet, names localNames) {
	fmt.Fprintf(body, "func bracketLoadConfig() (*%s, error) {\n", config.TypeName)
	fmt.Fprintf(body, "\t%s := &%s{}\n", names.Config, config.TypeName)
	for _, field := range config.Fields {
		body.WriteString("\t{\n")
		renderConfigField(body, field, imports, names)
		body.WriteString("\t}\n")
	}
	fmt.Fprintf(body, "\treturn %s, nil\n", names.Config)
	body.WriteString("}\n\n")
}

func renderConfigField(body *bytes.Buffer, field ConfigField, imports *importSet, names localNames) {
	osAlias := imports.add("os", "os")
	env := strconv.Quote(field.Env)

	if field.Kind == ConfigDuration {
		imports.add("time", "time")
	}

	if field.Kind == ConfigString {
		fmt.Fprintf(body, "\t\tif %s := %s.Getenv(%s); %s != \"\" {\n",
			names.Value, osAlias, env, names.Value)
		fmt.Fprintf(body, "\t\t\t%s.%s = %s\n", names.Config, field.Name, names.Value)
		renderConfigFallback(body, field, imports, names)
		return
	}

	expression := configParseExpression(field.Kind, imports, names.Value)
	fmtAlias := imports.add("fmt", "fmt")
	fmt.Fprintf(body, "\t\tif %s := %s.Getenv(%s); %s != \"\" {\n",
		names.Value, osAlias, env, names.Value)
	fmt.Fprintf(body, "\t\t\t%s, %s := %s\n", names.Parsed, names.ParseErr, expression)
	fmt.Fprintf(body, "\t\t\tif %s != nil {\n", names.ParseErr)
	fmt.Fprintf(body, "\t\t\t\treturn nil, %s.Errorf(\"bracket: config: %%s: %%w\", %s, %s)\n",
		fmtAlias, env, names.ParseErr)
	body.WriteString("\t\t\t}\n")
	fmt.Fprintf(body, "\t\t\t%s.%s = %s\n", names.Config, field.Name, names.Parsed)
	renderConfigFallback(body, field, imports, names)
}

func renderConfigFallback(body *bytes.Buffer, field ConfigField, imports *importSet, names localNames) {
	switch {
	case field.Required:
		fmtAlias := imports.add("fmt", "fmt")
		fmt.Fprintf(body, "\t\t} else {\n\t\t\treturn nil, %s.Errorf(\"bracket: config: %%s is required\", %s)\n\t\t}\n",
			fmtAlias, strconv.Quote(field.Env))
	case field.HasDefault:
		fmt.Fprintf(body, "\t\t} else {\n\t\t\t%s.%s = %s\n\t\t}\n",
			names.Config, field.Name, field.Default)
	default:
		body.WriteString("\t\t}\n")
	}
}

func configParseExpression(kind ConfigKind, imports *importSet, value string) string {
	switch kind {
	case ConfigBool:
		return imports.add("strconv", "strconv") + ".ParseBool(" + value + ")"
	case ConfigInt:
		return imports.add("strconv", "strconv") + ".Atoi(" + value + ")"
	case ConfigInt64:
		return imports.add("strconv", "strconv") + ".ParseInt(" + value + ", 10, 64)"
	case ConfigUint64:
		return imports.add("strconv", "strconv") + ".ParseUint(" + value + ", 10, 64)"
	case ConfigFloat64:
		return imports.add("strconv", "strconv") + ".ParseFloat(" + value + ", 64)"
	case ConfigDuration:
		return imports.add("time", "time") + ".ParseDuration(" + value + ")"
	default:
		return ""
	}
}
