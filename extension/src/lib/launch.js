/** Wake the local app without exposing any download data in a protocol URL. */
import { api } from './browser.js';
import { log } from './log.js';

const STARTUP_MS = 8000;
const RETRY_MS = 250;
const page = api.runtime.getURL('launch/launch.html');

export async function launch(probe) {
  let tab;
  try {
    // The extension needs host access to discover the app after it starts.
    if (api.permissions?.contains &&
        !(await api.permissions.contains({ origins: ['http://127.0.0.1/*'] }))) return null;

    // Navigating an extension page works in MV3 service workers and gives
    // users a real link when the browser requires a click for custom schemes.
    tab = await api.tabs.create({ url: page, active: true });
    const deadline = Date.now() + STARTUP_MS;
    while (Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, RETRY_MS));
      const result = await probe();
      if (result) return result;
    }
  } catch (err) {
    log.warn('Could not open GoDownload:', err.message);
  } finally {
    if (tab?.id != null) {
      // Never close a tab the user has navigated away from the launch page.
      const current = await api.tabs.get(tab.id).catch(() => null);
      if (current?.url === page && !current.pendingUrl) {
        await api.tabs.remove(tab.id).catch(() => {});
      }
    }
  }
  return null;
}
