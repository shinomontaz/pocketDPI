# Pocket DPI

Minimal DPI (Deep Packet Inspection) prototype using NFQUEUE for educational purposes.

## Requirements

### Linux
- Go 1.22+
- libnetfilter-queue-dev
- iptables
- root access

### Windows
- WSL2 with Ubuntu
- Go 1.22+ (in WSL)
- libnetfilter-queue-dev (in WSL)

## Installation

### Linux (Ubuntu/Debian)
```bash
sudo apt-get update
sudo apt-get install -y libnetfilter-queue-dev iptables golang-go

go mod download
```

### Windows (WSL2)
```bash
# In WSL terminal
sudo apt-get update
sudo apt-get install -y libnetfilter-queue-dev iptables

# Install Go if needed
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

go mod download
```

## Running
```bash
# Linux or WSL
sudo go run main.go
```

Program starts and listens on NFQUEUE 0.

Without iptables configuration, no packets will be received.

## Limitations

- Linux only (netfilter/NFQUEUE)
- Requires root/sudo
- Educational prototype, not production-ready