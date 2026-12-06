package staking

import "testing"

func testMember(id byte, power int64) ConsensusMember {
	return ConsensusMember{
		PublicKey: []byte{id},
		Power:     power,
	}
}

func TestStagedConsensusTurnover(t *testing.T) {
	current := []ConsensusMember{
		testMember(1, 100),
		testMember(2, 100),
		testMember(3, 100),
		testMember(4, 100),
	}

	target := []ConsensusMember{
		testMember(2, 100),
		testMember(3, 100),
		testMember(4, 100),
		testMember(5, 100),
	}

	for stage := 0; stage < 32; stage++ {
		next, reached, err :=
			PlanConsensusTransition(current, target)

		if err != nil {
			t.Fatal(err)
		}

		safe, err := SafeConsensusTransition(
			current, next,
		)

		if err != nil || !safe {
			t.Fatalf("invalid transition at stage %d: %v",
				stage, err)
		}

		if reached {
			got, _, err := membershipPower(next)
			if err != nil {
				t.Fatal(err)
			}

			want, _, err := membershipPower(target)
			if err != nil {
				t.Fatal(err)
			}

			if len(got) != len(want) {
				t.Fatal("incorrect final membership")
			}

			for key, power := range want {
				if got[key] != power {
					t.Fatal("incorrect final voting power")
				}
			}

			t.Logf("Target reached in %d stages", stage+1)
			return
		}

		current = next
	}

	t.Fatal("transition failed to converge")
}

func TestRejectAbruptPowerShift(t *testing.T) {
	previous := []ConsensusMember{
		testMember(1, 100),
		testMember(2, 100),
		testMember(3, 100),
		testMember(4, 100),
	}

	target := []ConsensusMember{
		testMember(1, 1000),
		testMember(2, 100),
		testMember(3, 100),
		testMember(4, 100),
	}

	safe, err := SafeConsensusTransition(previous, target)
	if err != nil {
		t.Fatal(err)
	}

	if safe {
		t.Fatal("abrupt voting power shift accepted")
	}
}
