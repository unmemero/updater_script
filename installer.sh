#!/bin/bash

APP_NAME="SystemUpdater"
INSTALL_DIR="$HOME/.local/bin"
DESKTOP_DIR="$HOME/.local/share/applications"

echo "🔨 Building the Updater..."
# Build the Go app
go build -o "$APP_NAME" main.go

if [ $? -ne 0 ]; then
    echo "❌ Build failed. Please check your Go code."
    exit 1
fi

echo "📂 Creating install directories..."
# Create the hidden bin folder if it doesn't exist
mkdir -p "$INSTALL_DIR"

echo "🚀 Installing Binary..."
# Move the binary to the hidden bin folder
mv "$APP_NAME" "$INSTALL_DIR/"

echo "📝 Creating Desktop Shortcut..."
# Create the .desktop file (The magic part)
cat <<EOF > "$DESKTOP_DIR/system-updater.desktop"
[Desktop Entry]
Type=Application
Name=System Updater
Comment=One-click system update
Exec=$INSTALL_DIR/$APP_NAME
Icon=system-software-update
Terminal=false
Categories=System;Utility;
EOF

# Make the desktop file executable (helps KDE trust it)
chmod +x "$DESKTOP_DIR/system-updater.desktop"

echo "✅ Installation Complete!"
echo "-----------------------------------------------------"
echo "👉 You can now find 'System Updater' in your Start Menu."
echo "👉 Right-click it and select 'Pin to Task Manager' (Taskbar)."
echo "-----------------------------------------------------"