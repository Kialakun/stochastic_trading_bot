 #!/bin/bash

CGO_ENABLED=0 go build -o ./build/app .
podman build -t "ghcr.io/kialakun/ctrader-tradebot-01" .
podman push "ghcr.io/kialakun/ctrader-tradebot-01"