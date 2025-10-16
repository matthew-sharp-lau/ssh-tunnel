package tunnel

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"ssh-tunnel/internal/config"
)

type Tunnel struct {
	config.TunnelConfig
	client   *ssh.Client
	ctx      context.Context
	cancel   context.CancelFunc
	mu       sync.Mutex
	closed   bool
}

func NewTunnel(tunnelConfig config.TunnelConfig) *Tunnel {
	ctx, cancel := context.WithCancel(context.Background())
	return &Tunnel{
		TunnelConfig: tunnelConfig,
		ctx:          ctx,
		cancel:       cancel,
	}
}

func (t *Tunnel) Connect() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return fmt.Errorf("tunnel is closed")
	}

	// Prepare SSH client configuration
	sshConfig := &ssh.ClientConfig{
		User: t.Username,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // In production, use proper host key verification
		Timeout: 30 * time.Second,
	}

	// Set authentication method based on config
	authMethods := []ssh.AuthMethod{}
	
	if t.PrivateKey != "" {
		signer, err := t.loadPrivateKey(t.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to load private key: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}
	
	if t.Password != "" {
		authMethods = append(authMethods, ssh.Password(t.Password))
	}
	
	if len(authMethods) == 0 {
		return fmt.Errorf("no authentication method provided")
	}
	
	sshConfig.Auth = authMethods

	// Connect to SSH server
	client, err := ssh.Dial("tcp", t.ServerAddr, sshConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to SSH server: %w", err)
	}

	t.client = client
	log.Printf("Connected to SSH server for tunnel %s", t.Name)

	// Start the appropriate tunnel based on type
	switch t.Type {
	case config.LocalForward:
		go t.startLocalForward()
	case config.RemoteForward:
		go t.startRemoteForward()
	case config.DynamicForward:
		go t.startDynamicForward()
	default:
		return fmt.Errorf("unsupported tunnel type: %s", t.Type)
	}

	return nil
}

func (t *Tunnel) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return nil
	}

	t.closed = true
	t.cancel()

	if t.client != nil {
		err := t.client.Close()
		t.client = nil
		log.Printf("Closed tunnel %s", t.Name)
		return err
	}

	return nil
}

func (t *Tunnel) CloseSSHConnection() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.client != nil {
		t.client.Close()
		t.client = nil
		log.Printf("Closed SSH connection for tunnel %s", t.Name)
	}
}

func (t *Tunnel) IsConnected() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	return t.client != nil && !t.closed
}

// Start local port forwarding
func (t *Tunnel) startLocalForward() {
	for {
		select {
		case <-t.ctx.Done():
			return
		default:
			if !t.ensureSSHConnection() {
				time.Sleep(1 * time.Second)
				continue
			}
			
			t.runLocalForwardListener()
		}
	}
}

func (t *Tunnel) runLocalForwardListener() {
	listener, err := net.Listen("tcp", t.LocalAddr)
	if err != nil {
		log.Printf("Failed to start local forward for tunnel %s: %v", t.Name, err)
		time.Sleep(5 * time.Second)
		return
	}
	defer listener.Close()

	log.Printf("Local forward listening on %s for tunnel %s", t.LocalAddr, t.Name)

	for {
		select {
		case <-t.ctx.Done():
			return
		default:
			if !t.ensureSSHConnection() {
				return // SSH connection lost
			}
			
			localConn, err := listener.Accept()
			if err != nil {
				log.Printf("Error accepting connection for tunnel %s: %v", t.Name, err)
				return
			}

			go t.handleLocalForwardConn(localConn)
		}
	}
}

func (t *Tunnel) handleLocalForwardConn(localConn net.Conn) {
	defer func() {
		// Ensure both connections are closed when function exits
		localConn.Close()
	}()
	
	if !t.ensureSSHConnection() {
		log.Printf("SSH client not available for tunnel %s", t.Name)
		return
	}

	remoteConn, err := t.client.Dial("tcp", t.RemoteAddr)
	if err != nil {
		log.Printf("Failed to dial remote address %s for tunnel %s: %v", t.RemoteAddr, t.Name, err)
		return
	}
	
	defer remoteConn.Close()
	
	// Log successful connection establishment
	log.Printf("Forwarding connection: local %s -> remote %s for tunnel %s", 
		localConn.RemoteAddr(), remoteConn.RemoteAddr(), t.Name)

	t.pipeConnections(localConn, remoteConn)
	log.Printf("Connection forwarding ended for tunnel %s", t.Name)
}

// Start remote port forwarding
func (t *Tunnel) startRemoteForward() {
	// Track permission errors to avoid endless retries
	permissionDenied := false
	permissionCheckTime := time.Time{}

	for {
		select {
		case <-t.ctx.Done():
			return
		default:
			if !t.ensureSSHConnection() {
				time.Sleep(1 * time.Second)
				continue
			}
			
			// If in permission-denied state, wait before retrying
			if permissionDenied {
				if time.Since(permissionCheckTime) < 5*time.Minute {
					time.Sleep(30 * time.Second) // Check every 30s if time is up
					continue
				} else {
					permissionDenied = false // Reset after timeout
				}
			}
			
			listener, err := t.client.Listen("tcp", t.RemoteAddr)
			if err != nil {
				log.Printf("Failed to start remote forward for tunnel %s: %v", t.Name, err)
				
				if strings.Contains(err.Error(), "tcpip-forward request denied by peer") {
					log.Printf("Remote forward permission denied for tunnel %s. Will not retry immediately.", t.Name)
					permissionDenied = true
					permissionCheckTime = time.Now()
					time.Sleep(30 * time.Second)
					continue
				} else {
					// For other errors, close SSH connection to trigger reconnection
					t.CloseSSHConnection()
					time.Sleep(1 * time.Second)
					continue
				}
			}

			log.Printf("Remote forward listening on %s for tunnel %s", t.RemoteAddr, t.Name)
			permissionDenied = false // Reset on successful listener creation

			// Handle connections from the listener
			if !t.handleRemoteForwardConnections(listener) {
				// If permission error occurred during accept, set the flag
				if strings.Contains(listener.Addr().String(), "denied") { // This is just for documentation
					permissionDenied = true
					permissionCheckTime = time.Now()
				}
			}
		}
	}
}

func (t *Tunnel) handleRemoteForwardConnections(listener net.Listener) bool {
	for {
		select {
		case <-t.ctx.Done():
			listener.Close()
			return false
		default:
			if !t.ensureSSHConnection() {
				listener.Close()
				return false
			}
			
			remoteConn, err := listener.Accept()
			if err != nil {
				log.Printf("Error accepting remote connection for tunnel %s: %v", t.Name, err)
				
				// Check if this is a permission error
				if strings.Contains(err.Error(), "tcpip-forward request denied by peer") {
					log.Printf("Remote forwarding permission error for tunnel %s.", t.Name)
					return false
				}
				
				listener.Close()
				return false
			}

			go t.handleRemoteForwardConn(remoteConn)
		}
	}
}

func (t *Tunnel) handleRemoteForwardConn(remoteConn net.Conn) {
	defer func() {
		// Ensure both connections are closed when function exits
		remoteConn.Close()
	}()
	
	localConn, err := net.Dial("tcp", t.LocalAddr)
	if err != nil {
		log.Printf("Failed to dial local address %s for tunnel %s: %v", t.LocalAddr, t.Name, err)
		return
	}
	
	defer localConn.Close()
	
	// Log successful connection establishment
	log.Printf("Forwarding connection: remote %s -> local %s for tunnel %s", 
		remoteConn.RemoteAddr(), localConn.RemoteAddr(), t.Name)

	t.pipeConnections(remoteConn, localConn)
	log.Printf("Connection forwarding ended for tunnel %s", t.Name)
}

// Start dynamic port forwarding (SOCKS proxy)
func (t *Tunnel) startDynamicForward() {
	for {
		select {
		case <-t.ctx.Done():
			return
		default:
			if !t.ensureSSHConnection() {
				time.Sleep(1 * time.Second)
				continue
			}
			
			t.runDynamicForwardListener()
		}
	}
}

func (t *Tunnel) runDynamicForwardListener() {
	listener, err := net.Listen("tcp", t.DynamicAddr)
	if err != nil {
		log.Printf("Failed to start dynamic forward for tunnel %s: %v", t.Name, err)
		time.Sleep(5 * time.Second)
		return
	}
	defer listener.Close()

	log.Printf("Dynamic forward listening on %s for tunnel %s", t.DynamicAddr, t.Name)

	for {
		select {
		case <-t.ctx.Done():
			return
		default:
			if !t.ensureSSHConnection() {
				return
			}
			
			clientConn, err := listener.Accept()
			if err != nil {
				log.Printf("Error accepting dynamic connection for tunnel %s: %v", t.Name, err)
				return
			}

			go t.handleDynamicForwardConn(clientConn)
		}
	}
}

func (t *Tunnel) handleDynamicForwardConn(clientConn net.Conn) {
	defer func() {
		// Ensure both connections are closed when function exits
		clientConn.Close()
	}()

	if !t.ensureSSHConnection() {
		log.Printf("SSH client not available for tunnel %s", t.Name)
		return
	}

	destAddr, err := t.parseSocks5Request(clientConn)
	if err != nil {
		log.Printf("Failed to parse SOCKS5 request for tunnel %s: %v", t.Name, err)
		return
	}

	remoteConn, err := t.client.Dial("tcp", destAddr)
	if err != nil {
		log.Printf("Failed to dial destination %s for tunnel %s: %v", destAddr, t.Name, err)
		return
	}
	
	defer remoteConn.Close()
	
	// Log successful connection establishment
	log.Printf("Forwarding SOCKS connection: client %s -> destination %s for tunnel %s", 
		clientConn.RemoteAddr(), destAddr, t.Name)

	// Send SOCKS5 response (success)
	response := []byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	clientConn.Write(response)

	t.pipeConnections(clientConn, remoteConn)
	log.Printf("SOCKS connection forwarding ended for tunnel %s", t.Name)
}

func (t *Tunnel) parseSocks5Request(conn net.Conn) (string, error) {
	buf := make([]byte, 256)

	// Read version identifier and number of methods
	_, err := conn.Read(buf[:2])
	if err != nil {
		return "", err
	}

	// Expect version 5
	if buf[0] != 0x05 {
		return "", fmt.Errorf("unsupported SOCKS version: %d", buf[0])
	}

	nMethods := int(buf[1])
	if nMethods <= 0 {
		return "", fmt.Errorf("invalid number of methods: %d", nMethods)
	}

	// Read authentication methods
	_, err = conn.Read(buf[:nMethods])
	if err != nil {
		return "", err
	}

	// Select method (0: no authentication)
	response := []byte{0x05, 0x00}
	conn.Write(response)

	// Read request
	_, err = conn.Read(buf[:4])
	if err != nil {
		return "", err
	}

	// Expect version 5, connect command, reserved byte
	if buf[0] != 0x05 || buf[1] != 0x01 || buf[2] != 0x00 {
		return "", fmt.Errorf("invalid SOCKS request")
	}

	// Parse address type
	addrType := buf[3]

	var destAddr string
	switch addrType {
	case 0x01: // IPv4
		_, err := conn.Read(buf[:6]) // 4 bytes IP + 2 bytes port
		if err != nil {
			return "", err
		}
		ip := net.IP(buf[:4])
		port := (int(buf[4]) << 8) | int(buf[5])
		destAddr = fmt.Sprintf("%s:%d", ip.String(), port)
	case 0x03: // Domain name
		_, err := conn.Read(buf[:1]) // Length of domain name
		if err != nil {
			return "", err
		}
		addrLen := int(buf[0])
		
		_, err = conn.Read(buf[:addrLen+2]) // Domain name + 2 bytes port
		if err != nil {
			return "", err
		}
		domain := string(buf[:addrLen])
		port := (int(buf[addrLen]) << 8) | int(buf[addrLen+1])
		destAddr = fmt.Sprintf("%s:%d", domain, port)
	case 0x04: // IPv6
		_, err := conn.Read(buf[:18]) // 16 bytes IPv6 + 2 bytes port
		if err != nil {
			return "", err
		}
		ip := net.IP(buf[:16])
		port := (int(buf[16]) << 8) | int(buf[17])
		destAddr = fmt.Sprintf("[%s]:%d", ip.String(), port)
	default:
		return "", fmt.Errorf("unsupported address type: %d", addrType)
	}

	return destAddr, nil
}

func (t *Tunnel) pipeConnections(conn1, conn2 net.Conn) {
	// Use a WaitGroup to wait for both copy operations to complete
	var wg sync.WaitGroup
	wg.Add(2)

	// Copy from conn1 to conn2
	go func() {
		defer wg.Done()
		_, err := io.Copy(conn1, conn2)
		if err != nil {
			log.Printf("Error copying data (conn2->conn1) for tunnel %s: %v", t.Name, err)
		}
	}()

	// Copy from conn2 to conn1
	go func() {
		defer wg.Done()
		_, err := io.Copy(conn2, conn1)
		if err != nil {
			log.Printf("Error copying data (conn1->conn2) for tunnel %s: %v", t.Name, err)
		}
	}()

	// Wait for both copies to finish, then close connections
	go func() {
		wg.Wait()
		conn1.Close()
		conn2.Close()
	}()

	// Wait indefinitely for the copy operations to complete
	wg.Wait()
}

// Helper to ensure SSH connection is active
func (t *Tunnel) ensureSSHConnection() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	return t.client != nil && !t.closed
}

func (t *Tunnel) loadPrivateKey(path string) (ssh.Signer, error) {
	key, err := t.readPrivateKeyFile(path)
	if err != nil {
		return nil, err
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, err
	}

	return signer, nil
}

func (t *Tunnel) readPrivateKeyFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}