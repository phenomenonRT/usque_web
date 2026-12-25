const $ = (id) => document.getElementById(id);

async function api(path, opts) {
  const res = await fetch(path, opts);
  return res.json();
}

async function refreshStatus() {
  const s = await api('/api/status');
  const badge = $('status-badge');
  if (s.running) {
    badge.textContent = `подключено (${s.mode})`;
    badge.className = 'badge ok';
    $('btn-connect').disabled = true;
    $('btn-disconnect').disabled = false;
  } else {
    badge.textContent = 'отключено';
    badge.className = 'badge off';
    $('btn-connect').disabled = false;
    $('btn-disconnect').disabled = true;
  }
  $('not-registered-row').style.display = s.registered ? 'none' : 'flex';
}

async function refreshLogs() {
  const lines = await api('/api/logs');
  const el = $('log');
  const atBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - 10;
  el.textContent = lines.join('\n');
  if (atBottom) el.scrollTop = el.scrollHeight;
}

$('btn-register').addEventListener('click', async () => {
  $('btn-register').disabled = true;
  const r = await api('/api/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ device_name: $('device-name').value }),
  });
  if (!r.ok) alert('Регистрация не удалась: ' + r.error + '\n' + (r.output || ''));
  $('btn-register').disabled = false;
  refreshStatus();
});

$('btn-connect').addEventListener('click', async () => {
  const r = await api('/api/connect', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      mode: $('mode').value,
      bind: $('bind').value,
      port: $('port').value,
      bypass: $('bypass').checked,
      bypass_sni: $('bypass-sni').value,
      http2: $('http2').checked,
    }),
  });
  if (!r.ok) alert('Не удалось подключиться: ' + r.error);
  refreshStatus();
});

$('btn-disconnect').addEventListener('click', async () => {
  const r = await api('/api/disconnect', { method: 'POST' });
  if (!r.ok) alert('Не удалось отключиться: ' + r.error);
  refreshStatus();
});

refreshStatus();
refreshLogs();
setInterval(refreshStatus, 1500);
setInterval(refreshLogs, 1000);
