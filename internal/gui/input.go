package gui

type textField struct {
	label  string
	value  []rune
	r      rect // where the field is drawn (also used for clicks)
	maxLen int
}

func (t *textField) insert(runes []rune) {
	for _, r := range runes {
		if len(t.value) >= t.maxLen {
			return
		}
		t.value = append(t.value, r)
	}
}

func (t *textField) backspace() {
	if len(t.value) > 0 {
		t.value = t.value[:len(t.value)-1]
	}
}
