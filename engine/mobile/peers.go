package mobile

import (
	"strings"

	"github.com/cometbft/cometbft/config"
)

func configurePeers(
	cfg *config.Config,
	peers []string,
) {
	cfg.P2P.PersistentPeers = strings.Join(peers, ",")
	cfg.P2P.PexReactor = true
}
