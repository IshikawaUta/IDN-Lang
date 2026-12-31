#ifndef AppVersion
  #define AppVersion "1.1.1"
#endif
#ifndef SourceDir
  #define SourceDir "..\dist-win"
#endif
#ifndef OutputDir
  #define OutputDir "..\dist-installer"
#endif
#ifndef IconFile
  #define IconFile "..\assets\icon.ico"
#endif

[Setup]
AppId=A7F5C4D2-1B3E-4F6A-9C8D-2E5B7A9F1C3D
AppName=IDN
AppVersion={#AppVersion}
AppVerName=IDN {#AppVersion}
AppPublisher=IshikawaUta
AppPublisherURL=https://github.com/IshikawaUta/IDN-Lang
AppSupportURL=https://github.com/IshikawaUta/IDN-Lang/issues
AppUpdatesURL=https://github.com/IshikawaUta/IDN-Lang/releases
DefaultDirName={autopf}\IDN
DefaultGroupName=IDN
DisableProgramGroupPage=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir={#OutputDir}
OutputBaseFilename=idn_{#AppVersion}_windows_amd64_setup
SetupIconFile={#IconFile}
UninstallDisplayIcon={app}\idn.ico
UninstallDisplayName=IDN {#AppVersion}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "{#SourceDir}\idn.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#IconFile}"; DestDir: "{app}"; DestName: "idn.ico"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\IDN"; Filename: "{app}\idn.exe"; IconFilename: "{app}\idn.ico"
Name: "{autodesktop}\IDN"; Filename: "{app}\idn.exe"; IconFilename: "{app}\idn.ico"; Tasks: desktopicon
