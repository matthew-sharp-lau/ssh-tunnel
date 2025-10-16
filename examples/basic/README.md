# SSH Tunnel Examples

This directory contains example configurations for different SSH tunnel scenarios.

## Basic Examples

### Local Port Forwarding

Forward local port 8080 to remote port 80:

```json
{
  "tunnels": [
    {
      "name": "web-forward",
      "type": "local",
      "local_addr": "127.0.0.1:8080",
      "remote_addr": "127.0.0.1:80",
      "server_addr": "example.com:22",
      "username": "user",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10,
      "enable": true
    }
  ]
}
```

### Dynamic Port Forwarding (SOCKS Proxy)

Create a SOCKS proxy on local port 1080:

```json
{
  "tunnels": [
    {
      "name": "socks-proxy",
      "type": "dynamic",
      "dynamic_addr": "127.0.0.1:1080",
      "server_addr": "example.com:22",
      "username": "user",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10,
      "enable": true
    }
  ]
}
```

### Multiple Tunnels with Selective Enablement

Configure multiple tunnels in one file with some disabled by default:

```json
{
  "tunnels": [
    {
      "name": "web-forward",
      "type": "local",
      "local_addr": "127.0.0.1:8080",
      "remote_addr": "127.0.0.1:80",
      "server_addr": "example.com:22",
      "username": "user",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10,
      "enable": true
    },
    {
      "name": "db-forward",
      "type": "local",
      "local_addr": "127.0.0.1:5433",
      "remote_addr": "127.0.0.1:5432",
      "server_addr": "example.com:22",
      "username": "user",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 15,
      "enable": true
    },
    {
      "name": "debug-tunnel",
      "type": "local",
      "local_addr": "127.0.0.1:9000",
      "remote_addr": "127.0.0.1:9001",
      "server_addr": "debug-server.com:22",
      "username": "user",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10,
      "enable": false
    }
  ]
}
```