interface GavelBuildInfo {
  version?: string;
  commit?: string;
  date?: string;
}

interface Window {
  __GAVEL__?: GavelBuildInfo;
  __GAVEL_UI__?: GavelBuildInfo;
}
