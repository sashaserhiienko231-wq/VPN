import Foundation
import NetworkExtension
import Combine

@objc(VPNClient)
public class VPNClient: NSObject {
    
    public static let shared = VPNClient()
    
    private let vpnManager = NEVPNManager.shared()
    private var cancellables = Set<AnyCancellable>()
    
    @objc public var isConnected: Bool {
        return vpnManager.connection.status == .connected
    }
    
    @objc public var connectionStatus: NEVPNStatus {
        return vpnManager.connection.status
    }
    
    private override init() {
        super.init()
        setupNotifications()
    }
    
    // MARK: - Public Methods
    
    @objc public func requestPermissions(completion: @escaping (Bool) -> Void) {
        vpnManager.loadFromPreferences { error in
            if let error = error {
                print("Failed to load VPN preferences: \(error)")
                completion(false)
                return
            }
            completion(true)
        }
    }
    
    @objc public func connect(
        protocolType: String,
        serverAddress: String,
        username: String,
        password: String,
        completion: @escaping (Bool, Error?) -> Void
    ) {
        requestPermissions { [weak self] success in
            guard let self = self, success else {
                completion(false, nil)
                return
            }
            
            self.setupVPNConfiguration(
                protocolType: protocolType,
                serverAddress: serverAddress,
                username: username,
                password: password
            ) { success, error in
                if success {
                    self.startVPNConnection(completion: completion)
                } else {
                    completion(false, error)
                }
            }
        }
    }
    
    @objc public func disconnect(completion: @escaping (Bool, Error?) -> Void) {
        vpnManager.connection.stopVPNTunnel()
        
        // Monitor disconnection
        vpnManager.connection.statusPublisher
            .filter { $0 == .disconnected }
            .first()
            .sink { _ in
                completion(true, nil)
            }
            .store(in: &cancellables)
        
        // Timeout after 10 seconds
        DispatchQueue.main.asyncAfter(deadline: .now() + 10) {
            if self.vpnManager.connection.status != .disconnected {
                completion(false, nil)
            }
        }
    }
    
    @objc public func getConnectionStats(completion: @escaping (VPNStats?) -> Void) {
        // Get connection statistics from the system
        // This would need to be implemented based on the specific protocol
        let stats = VPNStats(
            bytesSent: 0,
            bytesReceived: 0,
            connectedAt: Date(),
            duration: 0
        )
        completion(stats)
    }
    
    // MARK: - Private Methods
    
    private func setupNotifications() {
        NotificationCenter.default.publisher(for: .NEVPNStatusDidChange)
            .sink { [weak self] notification in
                self?.handleVPNStatusChange(notification)
            }
            .store(in: &cancellables)
    }
    
    private func handleVPNStatusChange(_ notification: Notification) {
        guard let connection = notification.object as? NEVPNConnection else { return }
        
        switch connection.status {
        case .connected:
            print("VPN Connected")
            NotificationCenter.default.post(name: .vpnConnected, object: nil)
        case .disconnected:
            print("VPN Disconnected")
            NotificationCenter.default.post(name: .vpnDisconnected, object: nil)
        case .connecting:
            print("VPN Connecting...")
            NotificationCenter.default.post(name: .vpnConnecting, object: nil)
        case .disconnecting:
            print("VPN Disconnecting...")
            NotificationCenter.default.post(name: .vpnDisconnecting, object: nil)
        case .reasserting:
            print("VPN Reasserting...")
        case .invalid:
            print("VPN Invalid")
        @unknown default:
            print("Unknown VPN status")
        }
    }
    
    private func setupVPNConfiguration(
        protocolType: String,
        serverAddress: String,
        username: String,
        password: String,
        completion: @escaping (Bool, Error?) -> Void
    ) {
        let protocolConfiguration: NEVPNProtocol
        
        switch protocolType.lowercased() {
        case "ikev2":
            protocolConfiguration = setupIKEv2Configuration(
                serverAddress: serverAddress,
                username: username,
                password: password
            )
        case "wireguard":
            protocolConfiguration = setupWireGuardConfiguration(
                serverAddress: serverAddress,
                username: username,
                password: password
            )
        default:
            // Default to IKEv2 for iOS
            protocolConfiguration = setupIKEv2Configuration(
                serverAddress: serverAddress,
                username: username,
                password: password
            )
        }
        
        vpnManager.protocolConfiguration = protocolConfiguration
        vpnManager.localizedDescription = "VPN Client"
        vpnManager.isEnabled = true
        
        vpnManager.saveToPreferences { error in
            if let error = error {
                print("Failed to save VPN preferences: \(error)")
                completion(false, error)
            } else {
                completion(true, nil)
            }
        }
    }
    
    private func setupIKEv2Configuration(
        serverAddress: String,
        username: String,
        password: String
    ) -> NEVPNProtocol {
        let ikev2Protocol = NEVPNProtocolIKEv2()
        
        ikev2Protocol.serverAddress = serverAddress
        ikev2Protocol.username = username
        ikev2Protocol.passwordReference = getKeychainPasswordReference(for: username)
        ikev2Protocol.authenticationMethod = .none
        ikev2Protocol.useExtendedAuthentication = true
        ikev2Protocol.disconnectOnSleep = false
        
        // IKEv2 Security Settings
        ikev2Protocol.childSecurityAssociationParameters.encryptionAlgorithm = .algorithmAES256GCM
        ikev2Protocol.childSecurityAssociationParameters.integrityAlgorithm = .SHA256
        ikev2Protocol.childSecurityAssociationParameters.diffieHellmanGroup = .group14
        ikev2Protocol.childSecurityAssociationParameters.lifetimeMinutes = 60
        
        ikev2Protocol.ikeSecurityAssociationParameters.encryptionAlgorithm = .algorithmAES256GCM
        ikev2Protocol.ikeSecurityAssociationParameters.integrityAlgorithm = .SHA256
        ikev2Protocol.ikeSecurityAssociationParameters.diffieHellmanGroup = .group14
        ikev2Protocol.ikeSecurityAssociationParameters.lifetimeMinutes = 480
        
        return ikev2Protocol
    }
    
    private func setupWireGuardConfiguration(
        serverAddress: String,
        username: String,
        password: String
    ) -> NEVPNProtocol {
        // WireGuard configuration for iOS
        // Note: iOS doesn't natively support WireGuard, so this would need
        // a custom implementation using the Network framework
        let protocolConfiguration = NEVPNProtocol()
        protocolConfiguration.serverAddress = serverAddress
        
        return protocolConfiguration
    }
    
    private func getKeychainPasswordReference(for username: String) -> Data {
        // Store password in keychain and return reference
        let keychain = Keychain(service: "com.vpn.client")
        keychain[username] = password
        
        // This is a simplified approach - in production, you'd want to
        // properly handle keychain references
        return username.data(using: .utf8) ?? Data()
    }
    
    private func startVPNConnection(completion: @escaping (Bool, Error?) -> Void) {
        do {
            try vpnManager.connection.startVPNTunnel()
            
            // Monitor connection
            vpnManager.connection.statusPublisher
                .filter { $0 == .connected }
                .first()
                .sink { _ in
                    completion(true, nil)
                }
                .store(in: &cancellables)
            
            // Timeout after 30 seconds
            DispatchQueue.main.asyncAfter(deadline: .now() + 30) {
                if self.vpnManager.connection.status != .connected {
                    completion(false, nil)
                }
            }
            
        } catch {
            completion(false, error)
        }
    }
}

// MARK: - Supporting Types

public struct VPNStats {
    public let bytesSent: Int64
    public let bytesReceived: Int64
    public let connectedAt: Date
    public let duration: TimeInterval
    
    public init(bytesSent: Int64, bytesReceived: Int64, connectedAt: Date, duration: TimeInterval) {
        self.bytesSent = bytesSent
        self.bytesReceived = bytesReceived
        self.connectedAt = connectedAt
        self.duration = duration
    }
}

// MARK: - Extensions

extension Notification.Name {
    static let vpnConnected = Notification.Name("VPNConnected")
    static let vpnDisconnected = Notification.Name("VPNDisconnected")
    static let vpnConnecting = Notification.Name("VPNConnecting")
    static let vpnDisconnecting = Notification.Name("VPNDisconnecting")
}

extension NEVPNConnection {
    var statusPublisher: AnyPublisher<NEVPNStatus, Never> {
        NotificationCenter.default
            .publisher(for: .NEVPNStatusDidChange, object: self)
            .compactMap { $0.object as? NEVPNConnection }
            .map { $0.status }
            .eraseToAnyPublisher()
    }
}
