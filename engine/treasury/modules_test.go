package treasury

import "testing"

func TestTreasuryModules(t *testing.T) {
	modules := Modules()

	if len(modules) != 3 {
		t.Fatal("expected three treasury modules")
	}

	seen := make(map[string]bool)

	for _, module := range modules {
		if module == "" || seen[module] {
			t.Fatal("invalid treasury identity")
		}

		seen[module] = true
	}
}

func TestModuleListIsolation(t *testing.T) {
	modules := Modules()
	modules[0] = "modified"

	if Modules()[0] != ConsensusModule {
		t.Fatal("treasury identity mutated")
	}
}
