#ifndef AppVersion
  #define AppVersion "3.1.0"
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
ChangesEnvironment=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "{#SourceDir}\idn.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#IconFile}"; DestDir: "{app}"; DestName: "idn.ico"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\IDN"; Filename: "{app}\idn.exe"; Parameters: "repl"; IconFilename: "{app}\idn.ico"
Name: "{autodesktop}\IDN"; Filename: "{app}\idn.exe"; Parameters: "repl"; IconFilename: "{app}\idn.ico"; Tasks: desktopicon

[Registry]
Root: HKLM; Subkey: "SYSTEM\CurrentControlSet\Control\Session Manager\Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; Check: NeedsAddPath(ExpandConstant('{app}'))

[Code]
const
  EnvKey = 'SYSTEM\CurrentControlSet\Control\Session Manager\Environment';

function NormalizeDir(const Dir: string): string;
var
  Done: Boolean;
begin
  Result := UpperCase(Trim(Dir));
  Done := False;
  while (not Done) and (Length(Result) > 1) do
  begin
    if Result[Length(Result)] = '\' then
      Delete(Result, Length(Result), 1)
    else
      Done := True;
  end;
end;

function NeedsAddPath(Param: string): Boolean;
var
  PathValue, Part: string;
  I, Start: Integer;
  Boundary: Boolean;
begin
  if not RegQueryStringValue(HKLM, EnvKey, 'Path', PathValue) then
  begin
    Result := True;
    Exit;
  end;
  Result := True;
  Start := 1;
  for I := 1 to Length(PathValue) + 1 do
  begin
    Boundary := False;
    if I > Length(PathValue) then
      Boundary := True
    else if PathValue[I] = ';' then
      Boundary := True;
    if Boundary then
    begin
      Part := Copy(PathValue, Start, I - Start);
      if NormalizeDir(Part) = NormalizeDir(Param) then
      begin
        Result := False;
        Exit;
      end;
      Start := I + 1;
    end;
  end;
end;

procedure RemoveFromPath;
var
  PathValue, NewValue, Part: string;
  I, Start: Integer;
  Boundary, Removed: Boolean;
begin
  if not RegQueryStringValue(HKLM, EnvKey, 'Path', PathValue) then
    Exit;
  NewValue := '';
  Start := 1;
  Removed := False;
  for I := 1 to Length(PathValue) + 1 do
  begin
    Boundary := False;
    if I > Length(PathValue) then
      Boundary := True
    else if PathValue[I] = ';' then
      Boundary := True;
    if Boundary then
    begin
      Part := Copy(PathValue, Start, I - Start);
      if NormalizeDir(Part) = NormalizeDir(ExpandConstant('{app}')) then
        Removed := True
      else if Part <> '' then
      begin
        if NewValue = '' then
          NewValue := Part
        else
          NewValue := NewValue + ';' + Part;
      end;
      Start := I + 1;
    end;
  end;
  if Removed then
    RegWriteExpandStringValue(HKLM, EnvKey, 'Path', NewValue);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    RemoveFromPath;
end;
