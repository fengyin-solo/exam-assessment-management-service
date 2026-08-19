package report

type Parser struct{}

func (Parser) Parse(values []string) []string {
	return append([]string(nil), values...)
}
