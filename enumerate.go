package gospell

import "strings"

// EnumerateWords yields every word accepted by gs.Spell across dictionary stems,
// affix expansions, and surface forms.
func (gs *GoSpell) EnumerateWords(yield func(word string) error) error {
	seen := make(map[string]struct{}, len(gs.dict))

	emit := func(candidate string) error {
		if candidate == "" {
			return nil
		}
		if _, ok := seen[candidate]; ok {
			return nil
		}
		if !gs.Spell(candidate) {
			return nil
		}
		seen[candidate] = struct{}{}
		return yield(candidate)
	}

	// 1. Expand each dictionary word with its attached flags via dictConfig.expand.
	for word := range gs.dict {
		spec := word
		if flagSet, ok := gs.wordFlags[word]; ok && len(flagSet) > 0 {
			flags := make([]string, 0, len(flagSet))
			for f := range flagSet {
				flags = append(flags, f)
			}
			spec = word + "/" + strings.Join(flags, "")
		}

		if gs.affix != nil {
			expanded, err := gs.affix.expand(spec)
			if err == nil {
				for _, form := range expanded {
					if err := emit(form); err != nil {
						return err
					}
				}
			}
		}

		if err := emit(word); err != nil {
			return err
		}
	}

	// 2. Include pre-recorded surface forms if present.
	for surface := range gs.surfaces {
		if err := emit(surface); err != nil {
			return err
		}
	}

	return nil
}
