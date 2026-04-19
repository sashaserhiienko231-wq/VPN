#!/bin/bash

# VPN Application Build Script
# This script builds all components of the VPN application

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if we're in the right directory
if [ ! -f "ARCHITECTURE.md" ]; then
    print_error "Please run this script from the VPN root directory"
    exit 1
fi

print_status "Starting VPN application build process..."

# Create build directory
mkdir -p build
cd build

# Build Backend (Go)
print_status "Building backend service..."
cd ../backend
if command -v go &> /dev/null; then
    go mod tidy
    go build -o ../build/vpn-backend .
    print_success "Backend built successfully"
else
    print_error "Go is not installed. Please install Go to build the backend."
    exit 1
fi
cd ..

# Build VPN Core (Rust)
print_status "Building VPN core library..."
cd vpn-core
if command -v cargo &> /dev/null; then
    cargo build --release
    cp target/release/libvpn_core.* ../build/
    print_success "VPN core library built successfully"
else
    print_error "Rust/Cargo is not installed. Please install Rust to build the VPN core."
    exit 1
fi
cd ..

# Build Android App
print_status "Building Android application..."
cd android
if command -v ./gradlew &> /dev/null; then
    ./gradlew assembleRelease
    cp app/build/outputs/apk/release/app-release.apk ../build/vpn-android.apk
    print_success "Android app built successfully"
else
    print_warning "Android Gradle wrapper not found. Skipping Android build."
fi
cd ..

# Build iOS App (macOS only)
if [[ "$OSTYPE" == "darwin"* ]]; then
    print_status "Building iOS application..."
    cd ios
    if command -v xcodebuild &> /dev/null; then
        xcodebuild -project VPNClient.xcodeproj -scheme VPNClient -destination generic/platform=iOS -configuration Release archive
        print_success "iOS app built successfully"
    else
        print_warning "Xcode is not installed. Skipping iOS build."
    fi
    cd ..
else
    print_warning "Not on macOS. Skipping iOS build."
fi

# Build Desktop App
print_status "Building desktop application..."
cd desktop
if command -v npm &> /dev/null; then
    npm install
    npm run build
    npm run package
    print_success "Desktop app built successfully"
else
    print_warning "Node.js/npm is not installed. Skipping desktop build."
fi
cd ..

# Build Web Interface (optional)
print_status "Building web interface..."
if [ -d "web" ]; then
    cd web
    if command -v npm &> /dev/null; then
        npm install
        npm run build
        print_success "Web interface built successfully"
    else
        print_warning "Node.js/npm is not installed. Skipping web build."
    fi
    cd ..
else
    print_warning "Web interface directory not found. Skipping web build."
fi

# Create distribution package
print_status "Creating distribution package..."
cd build

# Create package structure
mkdir -p vpn-package/{backend,desktop,mobile,docs}

# Copy files
cp vpn-backend vpn-package/backend/
if [ -f "vpn-android.apk" ]; then
    cp vpn-android.apk vpn-package/mobile/
fi

if [ -d "../desktop/release" ]; then
    cp -r ../desktop/release/* vpn-package/desktop/
fi

# Copy documentation
cp ../README.md ../ARCHITECTURE.md vpn-package/docs/

# Create installation script
cat > vpn-package/install.sh << 'EOF'
#!/bin/bash
# VPN Application Installation Script

echo "VPN Application Package"
echo "========================"
echo ""
echo "This package contains:"
echo "- Backend service (Go)"
echo "- Desktop application (Electron)"
echo "- Mobile applications (Android/iOS)"
echo "- Documentation"
echo ""
echo "Please refer to the documentation in the docs/ folder for installation instructions."
EOF

chmod +x vpn-package/install.sh

# Create archive
tar -czf vpn-package.tar.gz vpn-package/

print_success "Distribution package created: build/vpn-package.tar.gz"

cd ..

print_success "Build process completed successfully!"
print_status "Build artifacts are available in the 'build' directory"

# Display summary
echo ""
echo "Build Summary:"
echo "=============="
echo "- Backend: build/vpn-backend"
echo "- VPN Core: build/libvpn_core.*"
if [ -f "build/vpn-android.apk" ]; then
    echo "- Android: build/vpn-android.apk"
fi
if [ -d "build/release" ]; then
    echo "- Desktop: build/release/"
fi
echo "- Package: build/vpn-package.tar.gz"
echo ""
