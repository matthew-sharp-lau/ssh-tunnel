# Advanced SSH Tunnel Examples

This directory contains advanced example configurations for complex SSH tunnel scenarios.

## Plink Compatibility Example

### Reverse Tunnel (equivalent to plink command)

This configuration replicates the functionality of the following plink command:

```bash
plink.exe -ssh -N -i D:\assets\idkey\id_ed25519.ppk -R 0.0.0.0:8004:127.0.0.1:8004 root@ddd.orbxy.com
```

Configuration (Note: Convert .ppk to OpenSSH format first):
```json
{
  "tunnels": [
    {
      "name": "plink-reverse-tunnel-example",
      "type": "remote",
      "local_addr": "127.0.0.1:8004",
      "remote_addr": "0.0.0.0:8004",
      "server_addr": "ddd.orbxy.com:22",
      "username": "root",
      "private_key": "D:\\assets\\idkey\\id_ed25519",  // OpenSSH format, not .ppk
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10,
      "enable": true
    }
  ]
}
```

This creates a reverse tunnel where:
- The SSH tunnel client listens on local address `127.0.0.1:8004`
- The SSH server listens on `0.0.0.0:8004` (all interfaces)
- Traffic to the SSH server on port 8004 is forwarded to the client's local port 8004
- Uses the specified private key file for authentication

**Important**: The SSH tunnel application uses Go's standard SSH library which only supports OpenSSH key format. The original plink command uses a .ppk file (PuTTY format). To use this configuration, you must first convert your .ppk file to OpenSSH format using PuTTYgen:

1. Open PuTTYgen
2. Click "Load" and select your .ppk file
3. Go to "Conversions" → "Export OpenSSH key" 
4. Save the exported key file (without the .ppk extension)
5. Update the private_key path in the configuration to point to the OpenSSH format file

## Load Balancing Example

Configure multiple tunnels to the same service for redundancy:

```json
{
  "tunnels": [
    {
      "name": "primary-db-tunnel",
      "type": "local",
      "local_addr": "127.0.0.1:5433",
      "remote_addr": "127.0.0.1:5432",
      "server_addr": "primary-db-server.com:22",
      "username": "dbuser",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10,
      "enable": true
    },
    {
      "name": "secondary-db-tunnel",
      "type": "local",
      "local_addr": "127.0.0.1:5434",
      "remote_addr": "127.0.0.1:5432",
      "server_addr": "secondary-db-server.com:22",
      "username": "dbuser",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10,
      "enable": false
    }
  ]
}
```