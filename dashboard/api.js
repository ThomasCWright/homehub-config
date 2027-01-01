// Dialysis Timer API Client - Shared between desktop and mobile frontends
const DialysisAPI = (() => {
  const BASE_URL = `http://${window.location.hostname}:${window.location.port || '8100'}/dialysis/api`;

  async function status() {
    try {
      const res = await fetch(`${BASE_URL}/status`);
      return res.ok ? await res.json() : null;
    } catch (err) {
      setTimeout(status, 1000);
      return null;
    }
  }

  async function start(h, m) {
    const res = await fetch(`${BASE_URL}/start?hours=${h}&minutes=${m}`, { method: 'POST' });
    return res.ok ? await res.json() : null;
  }

  async function pause() {
    const res = await fetch(`${BASE_URL}/pause`, { method: 'POST' });
    return res.ok ? await res.json() : null;
  }

  async function resume() {
    const res = await fetch(`${BASE_URL}/resume`, { method: 'POST' });
    return res.ok ? await res.json() : null;
  }

  async function reset() {
    const res = await fetch(`${BASE_URL}/reset`, { method: 'POST' });
    return res.ok ? await res.json() : null;
  }

  function formatDuration(seconds) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    if (h > 0) return `${h}h ${m}m ${s}s`;
    if (m > 0) return `${m}m ${s}s`;
    return `${s}s`;
  }

  async function initUI(selector) {
    const pollFn = async () => {
      const status = await status();
      if (!status || !document.querySelector(selector)) return;

      // End Warning Banner (FR-006)
      const banner = document.getElementById('endWarningBanner');
      if (banner) {
        banner.classList.toggle('active', status.end_warning_active);
        banner.textContent = status.end_warning_active ? `Treatment ending soon! Remaining: ${status.remaining_seconds}s` : '';
      }

      // Next Event Display (FR-012) - show at top when in progress
      const nextEventDisplay = document.getElementById('nextEventDisplay');
      if (nextEventDisplay && status.status !== 'idle') {
        nextEventDisplay.style.display = 'block';
        nextEventDisplay.textContent = `${status.next_event} — ${status.next_event_minutes} min @ ${status.next_event_time}`;
      } else if (nextEventDisplay) {
        nextEventDisplay.style.display = 'none';
      }

      // Update metrics
      document.getElementById('rttDisplay').textContent = formatDuration(status.remaining_seconds);
      document.getElementById('rttSeconds').textContent = `${status.remaining_seconds}s`;
      document.getElementById('nextCountdownMin').textContent = `${status.next_event_minutes} min`;
      document.getElementById('nextCountdownExact').textContent = status.next_event_remaining || '—:—';
      document.getElementById('systemTime').textContent = status.system_time;
      document.getElementById('sessionInfo').textContent = status.session_info || status.status.toUpperCase();

      // Show/Hide controls (FR-011)
      const controlsSection = document.querySelector('.controls-section');
      if (controlsSection) {
        controlsSection.classList.toggle('hidden-controls', status.status === 'idle');
      }

      // State badge
      const stateBadge = document.getElementById('stateBadge');
      if (stateBadge) {
        stateBadge.textContent = status.status.toUpperCase();
        stateBadge.className = 'state-badge';
        const accentClass = status.status === 'running' ? 'accent-text' : null;
        stateBadge.classList.add(accentClass || '');
      }

      // Button states (FR-008)
      document.getElementById('startBtn')?.disabled = !(status.status === 'idle');
      document.getElementById('pauseBtn')?.disabled = status.status !== 'running';
      document.getElementById('resumeBtn')?.disabled = status.status !== 'paused';
      document.getElementById('resetBtn')?.disabled = status.status === 'idle';
    };

    pollFn();
    setInterval(pollFn, 1000);
  }

  return { status, start, pause, resume, reset, formatDuration, initUI };
})();