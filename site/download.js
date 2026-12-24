// Use the repository's latest published release. Never construct an installer URL
// from a version number or use GitHub's automatic source archives.
const repository = document.querySelector('#download').dataset.repository;
const releases = 'https://github.com/' + repository + '/releases';
const primary = document.querySelector('#primary-download');
const hint = document.querySelector('#download-hint');
const statusLine = document.querySelector('#release-status');
const platforms = { windows: 'Windows', macos: 'macOS', linux: 'Linux' };

function detectOS() {
  const platform = navigator.userAgentData?.platform || navigator.platform || '';
  const agent = navigator.userAgent;
  if (navigator.userAgentData?.mobile || /Android|iPhone|iPad|iPod|CrOS/i.test(agent) ||
      (/Mac/i.test(platform) && navigator.maxTouchPoints > 1)) return null;
  if (/^Win/i.test(platform)) return 'windows';
  if (/^Mac/i.test(platform)) return 'macos';
  if (/^Linux/i.test(platform)) return 'linux';
  return null;
}

function packageInfo(asset) {
  const { name, browser_download_url: url, size, state } = asset;
  if (state !== 'uploaded' || !(size > 0) || !url?.startsWith(releases + '/download/')) return null;
  const file = name.toLowerCase();
  const ext = file.split('.').pop();
  let os;
  if (['exe', 'msi', 'msix'].includes(ext)) os = 'windows';
  else if (['dmg', 'pkg'].includes(ext)) os = 'macos';
  else if (['deb', 'rpm', 'appimage'].includes(ext) || file === 'godownloadsetup') os = 'linux';
  else if (/\.(zip|tar\.gz|tar\.xz)$/.test(file)) {
    if (/macos|darwin|osx|\.app\.zip$/.test(file)) os = 'macos';
    else if (/windows|win32|win64/.test(file)) os = 'windows';
    else if (file.includes('linux')) os = 'linux';
  }
  if (!os) return null;
  const arch = /arm64|aarch64/.test(file) ? 'ARM64' :
    /x86_64|amd64|x64/.test(file) ? 'x64' : file.includes('universal') ? 'Universal' : '';
  const format = file === 'godownloadsetup' ? 'Setup' :
    ext === 'appimage' ? 'AppImage' : file.endsWith('.tar.' + ext) ? 'tar.' + ext : ext.toUpperCase();
  return { os, format, arch, url, name, mb: (size / 1000000).toFixed(1) + ' MB' };
}

function describe(pkg) {
  return [pkg.format, pkg.arch, pkg.mb].filter(Boolean).join(', ');
}

function allPlatforms() {
  const link = document.createElement('a');
  link.href = '#download';
  link.textContent = 'All platforms';
  return link;
}

function showRelease(release, os) {
  const packages = release.assets.map(packageInfo).filter(Boolean);
  const version = release.tag_name;
  statusLine.textContent = packages.length ? 'Latest release: ' + version :
    version + ' has no desktop downloads yet.';

  for (const [key, label] of Object.entries(platforms)) {
    const row = document.getElementById(key);
    const files = row.querySelector('.files');
    const matches = packages.filter(pkg => pkg.os === key);
    if (!matches.length) {
      files.textContent = 'Not in this release';
      continue;
    }
    row.classList.toggle('detected', key === os);
    files.replaceChildren(...matches.map(pkg => {
      const link = document.createElement('a');
      link.className = 'btn';
      link.href = pkg.url;
      link.textContent = describe(pkg);
      link.setAttribute('aria-label', 'Download for ' + label + ': ' + link.textContent);
      link.title = pkg.name;
      return link;
    }));
  }

  const choices = packages.filter(pkg => pkg.os === os);
  if (!choices.length) {
    hint.textContent = os ? 'No ' + platforms[os] + ' download in ' + version : 'For Windows, macOS and Linux';
    return;
  }
  primary.textContent = 'Download for ' + platforms[os];
  // With several packages, the visitor picks one from the list.
  primary.href = choices.length === 1 ? choices[0].url : '#' + os;
  const summary = choices.length === 1 ? describe(choices[0]) : choices.map(pkg => pkg.format).join(' or ');
  hint.replaceChildren(version + ', ' + summary + '. ', allPlatforms());
}

async function loadDownloads() {
  const os = detectOS();
  try {
    const response = await fetch('https://api.github.com/repos/' + repository + '/releases/latest', {
      credentials: 'omit', referrerPolicy: 'no-referrer', signal: AbortSignal.timeout(8000)
    });
    if (response.status === 404) {
      statusLine.textContent = 'No release has been published yet.';
      hint.textContent = 'No release yet';
      primary.textContent = 'See GitHub releases';
      primary.href = releases;
      return;
    }
    if (!response.ok) throw new Error('Release lookup failed');
    showRelease(await response.json(), os);
  } catch {
    statusLine.textContent = 'The latest version couldn’t be checked. GitHub has every download.';
    primary.textContent = 'Download from GitHub';
    primary.href = releases;
  }
}

loadDownloads();
