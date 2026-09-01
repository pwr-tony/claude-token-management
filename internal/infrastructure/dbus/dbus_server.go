package dbus

import (
	"fmt"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/tonymora/claude-token-management/internal/application/dto"
	"github.com/tonymora/claude-token-management/internal/application/service"
)

const (
	interfaceName = "com.orbita.ClaudeTokens"
	objectPath    = "/com/orbita/ClaudeTokens"
)

// introspection XML for the D-Bus interface
const introspectXML = `
<node>
	<interface name="com.orbita.ClaudeTokens">
		<method name="GetStatus">
			<arg direction="out" type="d" name="usage_percentage"/>
			<arg direction="out" type="s" name="status"/>
			<arg direction="out" type="s" name="reset_time"/>
			<arg direction="out" type="s" name="time_until_reset"/>
			<arg direction="out" type="x" name="tokens_used"/>
			<arg direction="out" type="x" name="tokens_limit"/>
			<arg direction="out" type="b" name="has_data"/>
		</method>
		<method name="GetUsagePercentage">
			<arg direction="out" type="d" name="percentage"/>
		</method>
		<method name="GetResetTime">
			<arg direction="out" type="s" name="reset_time"/>
		</method>
		<signal name="UsageUpdated">
			<arg type="d" name="percentage"/>
			<arg type="s" name="status"/>
		</signal>
		<property name="UsagePercentage" type="d" access="read"/>
		<property name="Status" type="s" access="read"/>
		<property name="ResetTime" type="s" access="read"/>
		<property name="TimeUntilReset" type="s" access="read"/>
		<property name="HasData" type="b" access="read"/>
	</interface>
</node>
`

// Server exposes the token service over D-Bus
type Server struct {
	conn         *dbus.Conn
	tokenService *service.TokenService
	serviceName  string
	mu           sync.RWMutex
	done         chan struct{}
}

// NewServer creates a new D-Bus server
func NewServer(tokenService *service.TokenService, serviceName string) *Server {
	return &Server{
		tokenService: tokenService,
		serviceName:  serviceName,
		done:         make(chan struct{}),
	}
}

// Start starts the D-Bus server
func (s *Server) Start() error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("failed to connect to session bus: %w", err)
	}
	s.conn = conn

	// Export the object
	if err := conn.Export(s, objectPath, interfaceName); err != nil {
		return fmt.Errorf("failed to export object: %w", err)
	}

	// Export introspection
	if err := conn.Export(introspect.Introspectable(introspectXML), objectPath,
		"org.freedesktop.DBus.Introspectable"); err != nil {
		return fmt.Errorf("failed to export introspection: %w", err)
	}

	// Export properties
	if err := conn.Export(s, objectPath, "org.freedesktop.DBus.Properties"); err != nil {
		return fmt.Errorf("failed to export properties: %w", err)
	}

	// Request the service name
	reply, err := conn.RequestName(s.serviceName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return fmt.Errorf("failed to request name: %w", err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("name already taken")
	}

	// Subscribe to token updates and emit signals
	go s.watchUpdates()

	return nil
}

// Stop stops the D-Bus server
func (s *Server) Stop() error {
	close(s.done)
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

// watchUpdates watches for token status updates and emits D-Bus signals
func (s *Server) watchUpdates() {
	updates := s.tokenService.Subscribe()
	defer s.tokenService.Unsubscribe(updates)

	for {
		select {
		case <-s.done:
			return
		case status, ok := <-updates:
			if !ok {
				return
			}
			s.emitUsageUpdated(status)
		}
	}
}

// emitUsageUpdated emits the UsageUpdated signal
func (s *Server) emitUsageUpdated(status dto.TokenStatus) {
	if s.conn == nil {
		return
	}

	err := s.conn.Emit(objectPath, interfaceName+".UsageUpdated",
		status.UsagePercentage, status.Status)
	if err != nil {
		// Log error but continue
	}
}

// D-Bus method implementations

// GetStatus returns the full token status
func (s *Server) GetStatus() (float64, string, string, string, int64, int64, bool, *dbus.Error) {
	status := s.tokenService.GetCurrentStatus()
	return status.UsagePercentage, status.Status, status.ResetTime,
		status.TimeUntilReset, status.TokensUsed, status.TokensLimit, status.HasData, nil
}

// GetUsagePercentage returns just the usage percentage
func (s *Server) GetUsagePercentage() (float64, *dbus.Error) {
	status := s.tokenService.GetCurrentStatus()
	return status.UsagePercentage, nil
}

// GetResetTime returns just the reset time
func (s *Server) GetResetTime() (string, *dbus.Error) {
	status := s.tokenService.GetCurrentStatus()
	return status.ResetTime, nil
}

// D-Bus property implementations

// Get implements org.freedesktop.DBus.Properties.Get
func (s *Server) Get(iface, prop string) (dbus.Variant, *dbus.Error) {
	if iface != interfaceName {
		return dbus.Variant{}, dbus.MakeFailedError(fmt.Errorf("unknown interface: %s", iface))
	}

	status := s.tokenService.GetCurrentStatus()

	switch prop {
	case "UsagePercentage":
		return dbus.MakeVariant(status.UsagePercentage), nil
	case "Status":
		return dbus.MakeVariant(status.Status), nil
	case "ResetTime":
		return dbus.MakeVariant(status.ResetTime), nil
	case "TimeUntilReset":
		return dbus.MakeVariant(status.TimeUntilReset), nil
	case "HasData":
		return dbus.MakeVariant(status.HasData), nil
	default:
		return dbus.Variant{}, dbus.MakeFailedError(fmt.Errorf("unknown property: %s", prop))
	}
}

// GetAll implements org.freedesktop.DBus.Properties.GetAll
func (s *Server) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	if iface != interfaceName {
		return nil, dbus.MakeFailedError(fmt.Errorf("unknown interface: %s", iface))
	}

	status := s.tokenService.GetCurrentStatus()

	return map[string]dbus.Variant{
		"UsagePercentage": dbus.MakeVariant(status.UsagePercentage),
		"Status":          dbus.MakeVariant(status.Status),
		"ResetTime":       dbus.MakeVariant(status.ResetTime),
		"TimeUntilReset":  dbus.MakeVariant(status.TimeUntilReset),
		"HasData":         dbus.MakeVariant(status.HasData),
	}, nil
}

// Set implements org.freedesktop.DBus.Properties.Set (read-only properties)
func (s *Server) Set(iface, prop string, value dbus.Variant) *dbus.Error {
	return dbus.MakeFailedError(fmt.Errorf("property %s is read-only", prop))
}
