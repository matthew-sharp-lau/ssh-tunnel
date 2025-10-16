# SSH Tunnel

A Go application for creating secure SSH tunnels with support for local, remote, and dynamic forwarding, persistent connections, auto-reconnection, and multi-connection management.

## Features

- **Three tunnel modes**: Local (`-L`), Remote (`-R`), and Dynamic (`-D`) forwarding
- **Persistent connections**: Connections are maintained until explicitly closed
- **Auto-reconnection**: Automatically attempts to reconnect when connections drop
- **Multi-connection support**: Manage multiple tunnels simultaneously
- **Configuration file**: Define tunnels in a JSON configuration file

## Installation

```bash
# Clone the repository
git clone <repository-url>
cd ssh-tunnel

# Build the application
go build -o ssh-tunnel ./cmd/ssh-tunnel

# Or install it
go install ./cmd/ssh-tunnel
```

## Building for Multiple Platforms

The project includes build scripts for cross-compilation to multiple platforms:

### Using Shell Script (Linux/macOS/WSL)
```bash
# Make the script executable
chmod +x build.sh

# Run the build script
./build.sh
```

### Using Batch File (Windows)
```cmd
# Run the batch script
build.bat
```

### Using Make
```bash
# Build for all platforms
make all-platforms

# Build for specific platform
make linux    # Linux builds
make windows  # Windows builds  
make darwin   # macOS builds
```

All binaries will be placed in the `dist/` directory.

## Configuration

The application uses a JSON configuration file to define tunnels. By default, it looks for `config.json` in the current directory, but you can specify a different path with the `-config` flag.

## Usage

```bash
ssh-tunnel -config config.json
```

## Configuration

The application uses a JSON configuration file to define tunnels. By default, it looks for `config.json` in the current directory, but you can specify a different path with the `-config` flag.

### Example Configuration

```json
{
  "tunnels": [
    {
      "name": "local-forward-tunnel",
      "type": "local",
      "local_addr": "127.0.0.1:8080",
      "remote_addr": "127.0.0.1:80",
      "server_addr": "example.com:22",
      "username": "myuser",
      "password": "mypassword",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10
    },
    {
      "name": "remote-forward-tunnel",
      "type": "remote",
      "local_addr": "127.0.0.1:9090",
      "remote_addr": "127.0.0.1:90",
      "server_addr": "example.com:22",
      "username": "myuser",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 15
    },
    {
      "name": "dynamic-forward-tunnel",
      "type": "dynamic",
      "dynamic_addr": "127.0.0.1:1080",
      "server_addr": "example.com:22",
      "username": "myuser",
      "private_key": "~/.ssh/id_rsa",
      "keep_alive": true,
      "reconnect": true,
      "reconnect_interval": 10
    }
  ]
}
```

### Configuration Options

- `name`: A unique identifier for the tunnel
- `type`: The type of tunnel ("local", "remote", or "dynamic")
- `local_addr`: Local address (for local and remote forwarding)
- `remote_addr`: Remote address (for local and remote forwarding)
- `dynamic_addr`: Address for dynamic forwarding (SOCKS proxy)
- `server_addr`: SSH server address in the format "host:port"
- `username`: SSH username
- `password`: SSH password (optional if using private key)
- `private_key`: Path to OpenSSH private key file (optional if using password). Note: This application only supports OpenSSH format keys (not PuTTY .ppk format). To use PuTTY keys, convert them to OpenSSH format first using PuTTYgen.
- `keep_alive`: Whether to keep the connection alive (not yet implemented in this basic version)
- `reconnect`: Whether to attempt reconnection when connection drops
- `reconnect_interval`: Interval in seconds between reconnection attempts
- `enable`: Whether to start this tunnel when the program starts (defaults to true if not specified)

## Tunnel Types

### Local Forwarding (`local`)

Forwards connections from a local port to a remote port through the SSH server:

```
Local machine:local_addr -> SSH server -> Remote machine:remote_addr
```

### Remote Forwarding (`remote`)

Forwards connections from a remote port on the SSH server to a local port:

```
Remote machine:remote_addr -> SSH server -> Local machine:local_addr
```

### Dynamic Forwarding (`dynamic`)

Sets up a SOCKS proxy server on the specified address. This creates a dynamic tunnel that can forward connections to various destinations through the SSH server:

```
Local SOCKS proxy -> SSH server -> Any destination
```

## Dependencies

This project uses the following external dependencies:

- `golang.org/x/crypto/ssh` - For SSH connectivity

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

MIT