#!/bin/bash

########################
# UNIVERSAL PACKAGE UPDATE
########################

# GENERAL CONFIGS
PACKAGE_LIST_PATH="$HOME/Documents/package_lists_backup"
LOG_PATH="/var/log/package_update_logs"
TIMESTAMP=$(date +"%y-%m-%d_%H-%M-%S")
BACKUP_ENABLED=false

# COLOR FUNCTIONS (Syntax fixed: remove params from parentheses)
set_red(){
    echo -e "\033[91;1m$1\033[0m"
}

set_green(){
    echo -e "\033[92;1m$1\033[0m"
}

set_yellow(){
    echo -e "\033[93;1m$1\033[0m"
}

set_blue(){
    echo -e "\033[94;1m$1\033[0m"
}

# ARGUMENT PARSING (Allows flags in any order)
parse_args() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            -b|--backup)
                BACKUP_ENABLED=true
                shift # Remove -b from processing
                ;;
            -p|--path)
                PACKAGE_LIST_PATH="$2"
                shift 2 # Remove -p and the path value
                ;;
            -h|--help)
                show_help
                exit 0
                ;;
            *)
                set_red "Unknown argument: $1"
                exit 1
                ;;
        esac
    done
}

show_help(){
    set_blue "====================Package Updater Script===================="
    echo "Usage: ./package_updater.sh [options]"
    echo ""
    set_yellow "Options:"
    echo "  -b, --backup            Enable backup of package lists before updating."
    echo "  -p, --path <path>      Specify custom path for package list backup. Default is '$PACKAGE_LIST_PATH'."
    echo "  -h, --help              Show this help message and exit."
    echo ""
}

# 1. CREATE PACKAGE LISTS BACKUP
backup_package_list(){
    local manager_name="$1"
    local list_cmd="$2"

    # Make path to list
    local list_file="$PACKAGE_LIST_PATH/${manager_name}_list.txt"
    set_blue "Backing up $manager_name lists to $list_file..."

    # Execute the listing command and save to file
    # We use eval to handle complex command strings
    eval "$list_cmd" > "$list_file" 2>/dev/null

    # Write error handling
    if [ $? -neq 0 ]; then
        set_red "Error writing file for $manager_name."
    else
        set_green "$manager_name list successfully saved."
    fi
}

# 2. CORE LOGIC
process_manager(){
    local manager_bin="$1"      # The binary (e.g., apt)
    local list_cmd="$2"         # Command to list packages
    local update_cmd="$3"       # Command to update

    # Check if the package manager exists on this system
    if command -v "$manager_bin" &> /dev/null; then
        set_blue "=== Detected $manager_bin ==="

        # Run backup if flag was set
        if [ "$BACKUP_ENABLED" = true ]; then
            backup_package_list "$manager_bin" "$list_cmd"
        fi

        # Run Update
        set_yellow "Updating $manager_bin..."
        # Interactive update (so user can type sudo password or confirm prompts)
        eval "$update_cmd"

        if [ $? -eq 0 ]; then
            set_green "$manager_bin update complete."
        else
            set_red "$manager_bin update failed."
        fi
        echo "--------------------------------"
    fi
}

# 3. MAIN EXECUTION
start_update(){
    # Pass all script arguments to the parser
    parse_args "$@"

    # Ensure Directories Exist
    if [ ! -d "$PACKAGE_LIST_PATH" ] && [ "$BACKUP_ENABLED" = true ]; then
        set_yellow "Creating backup directory: $PACKAGE_LIST_PATH"
        mkdir -p "$PACKAGE_LIST_PATH"
    fi

    if [ ! -d "$LOG_PATH" ]; then
        # Check if we have permission to create log path (often requires sudo for /var/log)
        if mkdir -p "$LOG_PATH" 2>/dev/null; then
             : # Do nothing, it worked
        else
             set_red "Cannot create $LOG_PATH (Permission denied). Logs will not be saved."
        fi
    fi

    # --- DEFINE MANAGERS HERE ---
    # Format: process_manager "binary_name" "list_command" "update_command"

    # APT (Debian/Ubuntu/Mint)
    process_manager "apt" "dpkg --get-selections" "sudo apt update && sudo apt upgrade -y"

    # PACMAN (Arch/Manjaro)
    process_manager "pacman" "pacman -Qe" "sudo pacman -Syu"

    # DNF (Fedora/RHEL)
    process_manager "dnf" "dnf list installed" "sudo dnf upgrade -y"

    # ZYPPER (OpenSUSE)
    process_manager "zypper" "zypper se --installed-only" "sudo zypper update"

    # FLATPAK (Universal)
    process_manager "flatpak" "flatpak list --app" "flatpak update -y"

    # SNAP (Universal)
    process_manager "snap" "snap list" "sudo snap refresh"

    # BREW (MacOS / LinuxBrew)
    process_manager "brew" "brew leaves" "brew upgrade"

    # YAY (Arch Linux AUR Helper)
    process_manager "yay" "yay -Q" "yay -Syu --noconfirm"

    # PARU (Arch Linux AUR Helper)
    process_manager "paru" "paru -Q" "paru -Syu --noconfirm"

    # XBPS (Void Linux)
    process_manager "xbps-install" "xbps-query -l" "sudo xbps-install -Su -y"

    # EOPKG (Solus)
    process_manager "eopkg" "eopkg li" "sudo eopkg up -y"

    # APK (Alpine Linux)
    process_manager "apk" "apk info" "sudo apk update && sudo apk upgrade"

    # SWUPD (Clear Linux)
    process_manager "swupd" "swupd bundle-list" "sudo swupd update"

    # PORTAGE (Gentoo)
    process_manager "emerge" "qlist -I" "sudo emerge --sync && sudo emerge --update --deep --newuse @world"

    # NIX (NixOS / Nixpkgs)
    process_manager "nix-env" "nix-env -q" "nix-env -u"

    # GUIX (GNU Guix)
    process_manager "guix" "guix package -I" "guix pull && guix package -u"

    # PKG (FreeBSD)
    process_manager "pkg" "pkg info" "sudo pkg upgrade -y"

    # SLACKPKG (Slackware)
    # Note: 'ls /var/log/packages' is the standard way to list in Slackware
    process_manager "slackpkg" "ls /var/log/packages" "sudo slackpkg update && sudo slackpkg upgrade-all"

    # MICRODNF (Minimal Fedora/RHEL)
    process_manager "microdnf" "microdnf list installed" "microdnf update -y"

    # URPMI (Mageia / Mandriva)
    process_manager "urpmi" "rpm -qa" "sudo urpmi --auto-update"

    set_green "System update sequence finished."
}

# Run the function with all arguments provided to the script
start_update "$@"
