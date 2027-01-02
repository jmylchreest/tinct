// Firefox starts the host on demand. Retry only while it is unavailable,
// including when the extension was installed before the first generation.
let host;
function connect() {
  if (host) return;
  host = browser.runtime.connectNative("io.github.jmylchreest.tinct");
  host.onMessage.addListener(({ colors, properties }) => {
    browser.theme.update({ colors, properties }).catch(console.error);
  });
  host.onDisconnect.addListener(() => {
    host = undefined;
    browser.alarms.create("reconnect", { delayInMinutes: 1 });
  });
}

browser.alarms.onAlarm.addListener(connect);
browser.runtime.onStartup.addListener(connect);
browser.runtime.onInstalled.addListener(connect);
connect();
