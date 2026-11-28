/// <reference types="vite/client" />
interface ImportMetaEnv {
  readonly VITE_MEDIA_BASE_URL?: string;
}
declare const __BUILD_TIME__: number;
/** SITE_URL at build time, for the browser bundle (see src/lib/site.ts); absent outside Vite builds, "" when unset. */
declare const __SITE_URL__: string | undefined;
