#ifndef AppVersion
  #define AppVersion "1.12.4"
#endif

[Setup]
AppId={{7B6F5C4E-8F29-4A31-9B18-8E5D2D4C6E10}
AppName=SoNovel
AppVersion={#AppVersion}
AppPublisher=zaofengyue
AppPublisherURL=https://github.com/zaofengyue/so-novel
DefaultDirName={localappdata}\SoNovel
DefaultGroupName=SoNovel
PrivilegesRequired=lowest
DisableProgramGroupPage=yes
OutputDir=..\dist
OutputBaseFilename=SoNovel-Setup-windows-x64
SetupIconFile=..\assets\logo.ico
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Create desktop shortcut (WebUI)"; GroupDescription: "Additional shortcuts:"

[Files]
Source: "..\target\SoNovel\*"; DestDir: "{app}"; Excludes: "config.ini"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "..\target\SoNovel\config.ini"; DestDir: "{app}"; Flags: onlyifdoesntexist

[Icons]
Name: "{group}\SoNovel WebUI"; Filename: "{app}\sonovel-webui.exe"; IconFilename: "{app}\sonovel-webui.exe"; WorkingDir: "{app}"
Name: "{group}\SoNovel TUI"; Filename: "{app}\sonovel.exe"; WorkingDir: "{app}"
Name: "{group}\SoNovel Config (config.ini)"; Filename: "{app}\config.ini"
Name: "{group}\Uninstall SoNovel"; Filename: "{uninstallexe}"
Name: "{userdesktop}\SoNovel WebUI"; Filename: "{app}\sonovel-webui.exe"; IconFilename: "{app}\sonovel-webui.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\sonovel-webui.exe"; Description: "Launch SoNovel WebUI"; Flags: nowait postinstall skipifsilent
