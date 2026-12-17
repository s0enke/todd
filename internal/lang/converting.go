package lang

// Converting is an adapter that knows where a value of a declared type
// becomes an interface (Q115, #1443): that is how fmt, encoding/json and
// reflect reach a field no line names.
type Converting interface {
	// ConversionsCommand asks, for the types declared on lines, the lines
	// where a value whose type contains one of them becomes an interface.
	ConversionsCommand(lines []Line) *Analysis
	// ParseConversions reads its stdout: those lines. An error means no
	// answer.
	ParseConversions(stdout []byte) ([]Line, error)
}
