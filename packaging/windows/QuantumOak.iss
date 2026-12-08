#define AppName "QuantumOak Grove"
#define AppVersion "0.1.0-alpha"

[Setup]
AppId=QuantumOakGrove
AppName={#AppName}
AppVersion={#AppVersion}
DefaultDirName={localappdata}\QuantumOak\Grove
DefaultGroupName=QuantumOak
OutputDir=output
OutputBaseFilename=QuantumOak-Grove-Setup
Compression=lzma2
SolidCompression=yes
PrivilegesRequired=lowest
WizardStyle=modern
UninstallDisplayName=QuantumOak Grove

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"

[Files]
Source: "payload\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs

[Icons]
Name: "{group}\QuantumOak Grove"; Filename: "{app}\qoak-manager.exe"; WorkingDir: "{app}"
Name: "{userdesktop}\QuantumOak Grove"; Filename: "{app}\qoak-manager.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\qoak-manager.exe"; Description: "Open QuantumOak Grove"; Flags: nowait postinstall skipifsilent
