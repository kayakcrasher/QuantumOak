package treasury

const (
	ConsensusModule  = "qoak_consensus_fees"
	FoundationModule = "qoak_foundation_fees"
	GroveModule      = "qoak_grove_fees"
)

func Modules() []string {
	return []string{
		ConsensusModule,
		FoundationModule,
		GroveModule,
	}
}
