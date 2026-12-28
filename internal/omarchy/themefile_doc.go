package omarchy

// The text side of theme.toml: where every table, key and value sits in the
// file, and edits that replace only those bytes. This is the only file that
// uses go-toml's unstable parser, which has no compatibility promise.

import (
	"errors"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	toml "github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

type tomlSpan struct{ start, end int }

type tomlHeader struct {
	path    []string
	array   bool // [[path]]
	inArray bool // array table, or inside one: never a target of an edit
	keys    []tomlSpan
}

type tomlEntry struct {
	path     []string // full path from the root
	keys     []tomlSpan
	span     tomlSpan // key through value
	value    tomlSpan
	inline   bool // the value is an inline table
	compound bool // the value is an array or an inline table
	parent   *tomlEntry
	children []*tomlEntry
	section  int // index of the header above it, -1 for the root table
	inArray  bool
}

type tomlDoc struct {
	text    string
	values  map[string]any
	headers []tomlHeader
	entries []*tomlEntry // every key, those inside inline tables included
}

var (
	reTomlBareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	reTomlSeconds = regexp.MustCompile(`[0-9]{2}:[0-9]{2}:[0-9]{2}`)
)

func damagedAt(text string, offset int) *ThemeFileError {
	e := &ThemeFileError{Code: ErrDamaged}
	if offset >= 0 && offset <= len(text) {
		e.Line = 1 + strings.Count(text[:offset], "\n")
	}
	return e
}

// parseTomlDoc reads text as Omarchy's Python does: TOML 1.0, without a byte
// order mark. go-toml also takes some of TOML 1.1, which is refused here.
func parseTomlDoc(text string) (*tomlDoc, error) {
	if !utf8.ValidString(text) || strings.HasPrefix(text, "\ufeff") {
		return nil, damagedAt(text, 0)
	}
	d := &tomlDoc{text: text, values: map[string]any{}}
	if err := toml.Unmarshal([]byte(text), &d.values); err != nil {
		e := &ThemeFileError{Code: ErrDamaged}
		var decodeError *toml.DecodeError
		if errors.As(err, &decodeError) {
			e.Line, _ = decodeError.Position()
		}
		return nil, e
	}

	p := unstable.Parser{}
	p.Reset([]byte(text))
	section := -1
	var table []string
	var arrays [][]string
	underArray := func(path []string) bool {
		return slices.ContainsFunc(arrays, func(a []string) bool { return hasPrefix(path, a) })
	}
	for p.NextExpression() {
		node := p.Expression()
		switch node.Kind {
		case unstable.Table, unstable.ArrayTable:
			h := tomlHeader{array: node.Kind == unstable.ArrayTable}
			for it := node.Key(); it.Next(); {
				key := it.Node()
				if newEscape(string(p.Raw(key.Raw))) {
					return nil, damagedAt(text, int(key.Raw.Offset))
				}
				h.path = append(h.path, string(key.Data))
				h.keys = append(h.keys, rawSpan(key))
			}
			if h.array {
				arrays = append(arrays, h.path)
			}
			h.inArray = underArray(h.path)
			table = h.path
			d.headers = append(d.headers, h)
			section = len(d.headers) - 1
		case unstable.KeyValue:
			if _, err := d.addEntry(&p, node, table, nil, section, underArray(table)); err != nil {
				return nil, err
			}
		}
	}
	if p.Error() != nil {
		return nil, &ThemeFileError{Code: ErrDamaged}
	}
	return d, nil
}

func rawSpan(n *unstable.Node) tomlSpan {
	return tomlSpan{int(n.Raw.Offset), int(n.Raw.Offset + n.Raw.Length)}
}

func (d *tomlDoc) addEntry(p *unstable.Parser, node *unstable.Node, base []string, parent *tomlEntry, section int, inArray bool) (*tomlEntry, error) {
	e := &tomlEntry{
		path:    slices.Clone(base),
		span:    rawSpan(node),
		parent:  parent,
		section: section,
		inArray: inArray,
	}
	for it := node.Key(); it.Next(); {
		key := it.Node()
		if newEscape(d.text[key.Raw.Offset : key.Raw.Offset+key.Raw.Length]) {
			return nil, damagedAt(d.text, int(key.Raw.Offset))
		}
		e.path = append(e.path, string(key.Data))
		e.keys = append(e.keys, rawSpan(key))
	}
	at := e.keys[len(e.keys)-1].end
	for at < e.span.end && strings.IndexByte(" \t=", d.text[at]) >= 0 {
		at++
	}
	e.value = tomlSpan{at, e.span.end}
	value := node.Value()
	e.inline = value.Kind == unstable.InlineTable
	e.compound = e.inline || value.Kind == unstable.Array
	d.entries = append(d.entries, e)

	if e.inline {
		if !strictInlineTable(d.text[e.value.start:e.value.end]) {
			return nil, damagedAt(d.text, e.value.start)
		}
		for it := value.Children(); it.Next(); {
			child := it.Node()
			if child.Kind != unstable.KeyValue {
				continue
			}
			entry, err := d.addEntry(p, child, e.path, e, section, inArray)
			if err != nil {
				return nil, err
			}
			e.children = append(e.children, entry)
		}
		return e, nil
	}
	return e, d.checkValue(p, value, e)
}

// checkValue refuses the TOML 1.1 forms inside a value.
func (d *tomlDoc) checkValue(p *unstable.Parser, node *unstable.Node, e *tomlEntry) error {
	switch node.Kind {
	case unstable.String:
		if newEscape(string(p.Raw(node.Raw))) {
			return damagedAt(d.text, int(node.Raw.Offset))
		}
	case unstable.LocalTime, unstable.LocalDateTime, unstable.DateTime:
		if !reTomlSeconds.Match(p.Raw(node.Raw)) {
			return damagedAt(d.text, int(node.Raw.Offset))
		}
	case unstable.InlineTable:
		// Inside an array, where its own extent is not known.
		if !strictInlineTable(d.text[e.value.start:e.value.end]) {
			return damagedAt(d.text, e.value.start)
		}
		for it := node.Children(); it.Next(); {
			if child := it.Node(); child.Kind == unstable.KeyValue {
				if err := d.checkValue(p, child.Value(), e); err != nil {
					return err
				}
			}
		}
	case unstable.Array:
		for it := node.Children(); it.Next(); {
			if err := d.checkValue(p, it.Node(), e); err != nil {
				return err
			}
		}
	}
	return nil
}

// newEscape reports the \e and \x escapes that TOML 1.1 added.
func newEscape(raw string) bool {
	if !strings.HasPrefix(raw, `"`) {
		return false
	}
	for i := 0; i+1 < len(raw); i++ {
		if raw[i] == '\\' {
			if raw[i+1] == 'e' || raw[i+1] == 'x' {
				return true
			}
			i++
		}
	}
	return false
}

// skipQuoted returns the index after the string or comment that starts at i,
// or i when none does.
func skipQuoted(s string, i int) int {
	switch s[i] {
	case '#':
		if n := strings.IndexByte(s[i:], '\n'); n >= 0 {
			return i + n
		}
		return len(s)
	case '"', '\'':
	default:
		return i
	}
	quote := s[i : i+1]
	if strings.HasPrefix(s[i:], quote+quote+quote) {
		quote = s[i : i+3]
	}
	for j := i + len(quote); j < len(s); j++ {
		if s[j] == '\\' && quote[0] == '"' {
			j++
		} else if strings.HasPrefix(s[j:], quote) {
			return j + len(quote)
		}
	}
	return len(s)
}

// strictInlineTable reports whether every inline table in a value is one line
// with no trailing comma, as TOML 1.0 has it.
func strictInlineTable(s string) bool {
	var open []byte
	comma := false
	for i := 0; i < len(s); i++ {
		inTable := len(open) > 0 && open[len(open)-1] == '{'
		if s[i] == '#' {
			if inTable {
				return false
			}
			i = skipQuoted(s, i) - 1
			continue
		}
		if next := skipQuoted(s, i); next != i {
			i, comma = next-1, false
			continue
		}
		switch s[i] {
		case '{', '[':
			open = append(open, s[i])
			comma = false
		case '}', ']':
			if s[i] == '}' && comma {
				return false
			}
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
			comma = false
		case ',':
			comma = true
		case '\n', '\r':
			if inTable {
				return false
			}
		case ' ', '\t':
		default:
			comma = false
		}
	}
	return true
}

func hasComment(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] == '#' {
			return true
		}
		if next := skipQuoted(value, i); next != i {
			i = next - 1
		}
	}
	return false
}

func hasPrefix(path, prefix []string) bool {
	return len(path) >= len(prefix) && slices.Equal(path[:len(prefix)], prefix)
}

// --- Editing ---

// tomlEditor changes a document one key at a time, and keeps beside it what the
// result has to decode to.
type tomlEditor struct {
	doc *tomlDoc
	// original is the file as the user has it, and renamed the names its
	// top-level tables had there, for the line of a refusal.
	original *tomlDoc
	renamed  map[string]string
	want     map[string]any
	changed  bool
}

func newTomlEditor(text string) (*tomlEditor, error) {
	doc, err := parseTomlDoc(text)
	if err != nil {
		return nil, err
	}
	want, err := parseTomlDoc(text)
	if err != nil {
		return nil, err
	}
	return &tomlEditor{doc: doc, original: doc, renamed: map[string]string{}, want: want.values}, nil
}

func unsafeEdit(path []string) *ThemeFileError {
	e := &ThemeFileError{Code: ErrUnsafeEdit}
	if len(path) > 0 {
		e.Section = strings.Join(path[:len(path)-1], ".")
		e.Key = path[len(path)-1]
	}
	return e
}

// refuse names the line in the file as it is on disk. The edits made so far in
// memory move lines, and a key they added has none there.
func (ed *tomlEditor) refuse(path []string) error {
	e := unsafeEdit(path)
	was := slices.Clone(path)
	if len(was) > 0 && ed.renamed[was[0]] != "" {
		was[0] = ed.renamed[was[0]]
	}
	for _, entry := range ed.original.entries {
		if !entry.inArray && slices.Equal(entry.path, was) {
			e.Line = 1 + strings.Count(ed.original.text[:entry.span.start], "\n")
			break
		}
	}
	return e
}

func (ed *tomlEditor) find(path []string) *tomlEntry {
	for _, e := range ed.doc.entries {
		if !e.inArray && slices.Equal(e.path, path) {
			return e
		}
	}
	return nil
}

// update replaces the text and requires it to still be a theme.toml.
func (ed *tomlEditor) update(text string, path []string) error {
	doc, err := parseTomlDoc(text)
	if err != nil {
		return unsafeEdit(path)
	}
	ed.doc, ed.changed = doc, true
	return nil
}

func (ed *tomlEditor) splice(span tomlSpan, with string, path []string) error {
	return ed.update(ed.doc.text[:span.start]+with+ed.doc.text[span.end:], path)
}

// set gives the key at path a value.
func (ed *tomlEditor) set(path []string, value any) error {
	table := ed.want
	for _, part := range path[:len(path)-1] {
		next, ok := table[part]
		if !ok {
			created := map[string]any{}
			table[part], table = created, created
			continue
		}
		if table, ok = next.(map[string]any); !ok {
			return ed.refuse(path)
		}
	}
	key := path[len(path)-1]
	entry := ed.find(path)
	if _, exists := table[key]; exists && entry == nil {
		return ed.refuse(path) // a table of that name, or one defined another way
	}
	table[key] = value

	if entry != nil {
		old := ed.doc.text[entry.value.start:entry.value.end]
		if entry.compound && hasComment(old) {
			return ed.refuse(path)
		}
		return ed.splice(entry.value, renderValue(value, old), path)
	}
	return ed.insert(path, renderValue(value, ""))
}

func (ed *tomlEditor) newline() string {
	if strings.Contains(ed.doc.text, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

func lineStart(text string, at int) int { return strings.LastIndexByte(text[:at], '\n') + 1 }

func lineEnd(text string, at int) int {
	if n := strings.IndexByte(text[at:], '\n'); n >= 0 {
		return at + n + 1
	}
	return len(text)
}

// addLine puts line after the line that ends at, indented like the one at like.
func (ed *tomlEditor) addLine(at int, like int, line string, path []string) error {
	text, nl := ed.doc.text, ed.newline()
	indent := ""
	if like >= 0 {
		start := lineStart(text, like)
		indent = text[start : start+len(text[start:])-len(strings.TrimLeft(text[start:], " \t"))]
	}
	line = indent + line + nl
	if at > 0 && text[at-1] != '\n' {
		line = nl + line
	}
	return ed.splice(tomlSpan{at, at}, line, path)
}

func renderKey(parts []string) string {
	rendered := make([]string, len(parts))
	for i, part := range parts {
		if reTomlBareKey.MatchString(part) {
			rendered[i] = part
		} else {
			rendered[i] = quoteBasic(part)
		}
	}
	return strings.Join(rendered, ".")
}

// insert adds a key the file does not have, in the form its table already has.
func (ed *tomlEditor) insert(path []string, value string) error {
	d := ed.doc
	parent := path[:len(path)-1]

	// An inline table is closed, so the key can only go inside it.
	var inline *tomlEntry
	for _, e := range d.entries {
		if e.inline && !e.inArray && hasPrefix(parent, e.path) && (inline == nil || len(e.path) > len(inline.path)) {
			inline = e
		}
	}
	if inline != nil {
		pair := renderKey(path[len(inline.path):]) + " = " + value
		if n := len(inline.children); n > 0 {
			at := inline.children[n-1].span.end
			return ed.splice(tomlSpan{at, at}, ", "+pair, path)
		}
		return ed.splice(inline.value, "{ "+pair+" }", path)
	}

	for i, h := range d.headers {
		if h.inArray || !slices.Equal(h.path, parent) {
			continue
		}
		last := h.keys[0].start
		like := -1
		for _, e := range d.entries {
			if e.section == i && e.parent == nil {
				last, like = e.span.end, e.span.start
			}
		}
		return ed.addLine(lineEnd(d.text, last), like, renderKey(path[len(parent):])+" = "+value, path)
	}

	// The table is made of dotted keys: add one more beside them.
	var beside *tomlEntry
	var base []string
	for _, e := range d.entries {
		if e.parent != nil || e.inArray || !hasPrefix(e.path, parent) {
			continue
		}
		var section []string
		if e.section >= 0 {
			section = d.headers[e.section].path
		}
		if len(section) < len(parent) && hasPrefix(parent, section) {
			beside, base = e, section
		}
	}
	if beside != nil {
		return ed.addLine(lineEnd(d.text, beside.span.end), beside.span.start, renderKey(path[len(base):])+" = "+value, path)
	}

	nl := ed.newline()
	block := "[" + renderKey(parent) + "]" + nl + renderKey(path[len(parent):]) + " = " + value + nl
	switch {
	case d.text == "":
	case strings.HasSuffix(d.text, "\n\n") || strings.HasSuffix(d.text, "\r\n\r\n"):
	case strings.HasSuffix(d.text, "\n"):
		block = nl + block
	default:
		block = nl + nl + block
	}
	at := len(d.text)
	return ed.splice(tomlSpan{at, at}, block, path)
}

// remove takes a key out, with its line, and with its table header when that
// leaves nothing under it.
func (ed *tomlEditor) remove(path []string) error {
	entry := ed.find(path)
	if entry == nil {
		return ed.refuse(path)
	}
	deletePath(ed.want, path)
	return ed.removeEntry(entry, path)
}

func (ed *tomlEditor) removeEntry(entry *tomlEntry, path []string) error {
	d := ed.doc
	if parent := entry.parent; parent != nil {
		i := slices.Index(parent.children, entry)
		switch {
		case len(parent.children) == 1:
			return ed.splice(parent.value, "{}", path)
		case i < len(parent.children)-1:
			return ed.splice(tomlSpan{entry.span.start, parent.children[i+1].span.start}, "", path)
		default:
			return ed.splice(tomlSpan{parent.children[i-1].span.end, entry.span.end}, "", path)
		}
	}
	line := tomlSpan{lineStart(d.text, entry.span.start), lineEnd(d.text, entry.span.end)}
	section := entry.section
	var header []string
	if section >= 0 {
		header = d.headers[section].path
	}
	if err := ed.splice(line, "", path); err != nil {
		return err
	}
	if section >= 0 {
		return ed.pruneHeader(section, header, path)
	}
	return nil
}

// pruneHeader removes an emptied [table] header. A comment in or on it keeps it.
func (ed *tomlEditor) pruneHeader(index int, header, path []string) error {
	d := ed.doc
	if index >= len(d.headers) || !slices.Equal(d.headers[index].path, header) || d.headers[index].array {
		return nil
	}
	for _, e := range d.entries {
		if e.section == index {
			return nil
		}
	}
	h := d.headers[index]
	start := lineStart(d.text, h.keys[0].start)
	end := lineEnd(d.text, h.keys[len(h.keys)-1].end)
	if strings.Contains(d.text[h.keys[len(h.keys)-1].end:end], "#") {
		return nil
	}
	next := len(d.text)
	if index+1 < len(d.headers) {
		next = lineStart(d.text, d.headers[index+1].keys[0].start)
	}
	if strings.TrimSpace(d.text[end:next]) != "" {
		return nil
	}
	return ed.splice(ed.withBlankBefore(tomlSpan{start, end}), "", path)
}

// withBlankBefore also takes the blank line above a removed block, when what
// follows does not need it.
func (ed *tomlEditor) withBlankBefore(block tomlSpan) tomlSpan {
	text := ed.doc.text
	if block.start == 0 {
		return block
	}
	above := lineStart(text, block.start-1)
	if strings.TrimSpace(text[above:block.start]) != "" {
		return block
	}
	if rest := text[block.end:]; rest == "" || strings.HasPrefix(rest, "\n") || strings.HasPrefix(rest, "\r\n") {
		block.start = above
	}
	return block
}

// removeTree takes out everything defined at or under path, however it is
// written.
func (ed *tomlEditor) removeTree(path []string) error {
	deletePath(ed.want, path)
	for limit := len(ed.doc.entries) + len(ed.doc.headers) + 1; limit > 0; limit-- {
		d := ed.doc
		if i := slices.IndexFunc(d.headers, func(h tomlHeader) bool { return hasPrefix(h.path, path) }); i >= 0 {
			h := d.headers[i]
			last := h.keys[len(h.keys)-1].end
			for _, e := range d.entries {
				if e.section == i && e.parent == nil {
					last = e.span.end
				}
			}
			block := tomlSpan{lineStart(d.text, h.keys[0].start), lineEnd(d.text, last)}
			if err := ed.splice(ed.withBlankBefore(block), "", path); err != nil {
				return err
			}
			continue
		}
		i := slices.IndexFunc(d.entries, func(e *tomlEntry) bool { return hasPrefix(e.path, path) })
		if i < 0 {
			return nil
		}
		if err := ed.removeEntry(d.entries[i], path); err != nil {
			return err
		}
	}
	return unsafeEdit(path)
}

// renameTop renames a top-level table everywhere it is written.
func (ed *tomlEditor) renameTop(old, name string) error {
	if _, exists := ed.want[name]; exists {
		return unsafeEdit([]string{name})
	}
	value, exists := ed.want[old]
	if !exists {
		return nil
	}
	delete(ed.want, old)
	ed.want[name] = value
	ed.renamed[name] = old

	var spans []tomlSpan
	for _, h := range ed.doc.headers {
		if h.path[0] == old {
			spans = append(spans, h.keys[0])
		}
	}
	for _, e := range ed.doc.entries {
		if e.section < 0 && e.parent == nil && e.path[0] == old {
			spans = append(spans, e.keys[0])
		}
	}
	slices.SortFunc(spans, func(a, b tomlSpan) int { return b.start - a.start })
	text := ed.doc.text
	for _, s := range spans {
		text = text[:s.start] + name + text[s.end:]
	}
	return ed.update(text, []string{old})
}

// result returns the edited text once it decodes to exactly what was meant.
func (ed *tomlEditor) result() (string, error) {
	if !sameToml(pruneEmpty(ed.doc.values), pruneEmpty(ed.want)) {
		return "", &ThemeFileError{Code: ErrUnsafeEdit}
	}
	return ed.doc.text, nil
}

func deletePath(table map[string]any, path []string) {
	for _, part := range path[:len(path)-1] {
		next, ok := table[part].(map[string]any)
		if !ok {
			return
		}
		table = next
	}
	delete(table, path[len(path)-1])
}

// pruneEmpty drops empty tables, which say nothing to Omarchy.
func pruneEmpty(table map[string]any) map[string]any {
	pruned := make(map[string]any, len(table))
	for key, value := range table {
		if sub, ok := value.(map[string]any); ok {
			if sub = pruneEmpty(sub); len(sub) == 0 {
				continue
			}
			value = sub
		}
		pruned[key] = value
	}
	return pruned
}

// sameToml compares decoded values, their types included.
func sameToml(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for key, value := range x {
			other, ok := y[key]
			if !ok || !sameToml(value, other) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		return ok && slices.EqualFunc(x, y, sameToml)
	case float64:
		y, ok := b.(float64)
		return ok && (x == y || math.IsNaN(x) && math.IsNaN(y))
	default:
		return reflect.DeepEqual(a, b)
	}
}

// --- Writing values ---

func quoteBasic(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				b.WriteString(`\u00`)
				if r < 0x10 {
					b.WriteByte('0')
				} else {
					b.WriteByte('1')
				}
				b.WriteString(strconv.FormatInt(int64(r&0xf), 16))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// renderValue writes a value as TOML, keeping the quotes of the one it replaces.
// Values are of the types go-toml decodes to.
func renderValue(value any, old string) string {
	switch v := value.(type) {
	case string:
		literal := strings.HasPrefix(old, "'") && !strings.HasPrefix(old, "'''")
		if literal && !strings.ContainsFunc(v, func(r rune) bool { return r == '\'' || r < 0x20 || r == 0x7f }) {
			return "'" + v + "'"
		}
		return quoteBasic(v)
	case bool:
		return strconv.FormatBool(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		s := strconv.FormatFloat(v, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eE") {
			s += ".0"
		}
		return s
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = renderValue(item, "")
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]any:
		if len(v) == 0 {
			return "{}"
		}
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		parts := make([]string, len(keys))
		for i, key := range keys {
			parts[i] = renderKey([]string{key}) + " = " + renderValue(v[key], "")
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	}
	return `""`
}
