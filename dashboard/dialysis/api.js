/**
 * HomeHub Dialysis Timer API Client
 * Handles all communication with /dialysis/api/* endpoints
 */

const api = {
  async status() {
    const response = await fetch('/dialysis/api/status');
    return response.json();
  },

  async start(hours, minutes) {
    const body = hours ? { hours, minutes } : null;
    const url = '?' + (body ? new URLSearchParams(body).toString() : '');
    const response = await fetch('/dialysis/api/start' + url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: body ? JSON.stringify(body) : null
    });
    return response.json();
  },

  async pause() {
    const response = await fetch('/dialysis/api/pause', { method: 'POST' });
    return response.json();
  },

  async resume() {
    const response = await fetch('/dialysis/api/resume', { method: 'POST' });
    return response.json();
  },

  async reset() {
    const response = await fetch('/dialysis/api/reset', { method: 'POST' });
    return response.json();
  }
};

// DOM-ready initialization
document.addEventListener('DOMContentLoaded', async () => {
  // Load current status on page load
  try {
    const status = await api.status();
    updateUI(status);
  } catch (err) {
    console.error('Failed to load status:', err);
  }

  // Wire up buttons
  const startBtn = document.getElementById('startBtn');
  const pauseBtn = document.getElementById('pauseBtn');
  const resumeBtn = document.getElementById('resumeBtn');
  const resetBtn = document.getElementById('resetBtn');
  const hoursInput = document.getElementById('hoursInput');
  const minutesInput = document.getElementById('minutesInput');

  startBtn.addEventListener('click', () => {
    api.start(parseInt(hoursInput.value, 10), parseInt(minutesInput.value, 10))
      .then(status => updateUI(status));
  });

  pauseBtn.addEventListener('click', async () => {
    await api.pause();
    const status = await api.status();
    updateUI(status);
  });

  resumeBtn.addEventListener('click', async () => {
    await api.resume();
    const status = await api.status();
    updateUI(status);
  });

  resetBtn.addEventListener('click', async () => {
    await api.reset();
    const status = await api.status();
    updateUI(status);
  });

  // Poll for timer updates every second (FR-009: auto-update without manual refresh)
  setInterval(async () => {
    const status = await api.status();
    updateUI(status);
  }, 1000);
});

function updateUI(status) {
  const stateBadge = document.getElementById('stateBadge');
  const endWarningBanner = document.getElementById('endWarningBanner');
  const nextEventDisplay = document.getElementById('nextEventDisplay');
  const rttDisplay = document.getElementById('rttDisplay');
  const rttSeconds = document.getElementById('rttSeconds');
  const nextCountdownMin = document.getElementById('nextCountdownMin');
  const nextCountdownExact = document.getElementById('nextCountdownExact');
  const systemTime = document.getElementById('systemTime');
  const sessionInfo = document.getElementById('sessionInfo');
  const sessionDetails = document.getElementById('sessionDetails');
  const controlsSection = document.querySelector('.controls-section');

  // FR-012: Next Event Display moves to top when in progress (show at top when not idle)
  nextEventDisplay.style.display = status.status === 'idle' ? 'none' : 'block';

  // FR-006: End Warning Banner - Active when remaining_seconds <= 900 (15 minutes)
  const remainingMin = Math.floor(status.remaining_seconds / 60);
  if (remainingMin <= 15 && status.status !== 'idle') {
    endWarningBanner.classList.add('active');
    endWarningBanner.textContent = `⚠️ END WARNING: ${remainingMin} minutes remaining - treatment finishing soon`;
  } else {
    endWarningBanner.classList.remove('active');
  }

  // Update state badge
  stateBadge.className = 'state-badge';
  if (status.status === 'idle') {
    stateBadge.textContent = 'Idle';
  } else if (status.status === 'running') {
    stateBadge.textContent = 'Running';
    stateBadge.style.borderColor = 'var(--accent)';
    stateBadge.style.background = 'linear-gradient(180deg, var(--accent), #0c4a6e)';
  } else if (status.status === 'paused') {
    stateBadge.textContent = 'Paused';
    stateBadge.style.borderColor = 'var(--amber)';
    stateBadge.style.background = 'linear-gradient(180deg, var(--amber), #78350f)';
  } else if (status.status === 'finished') {
    stateBadge.textContent = 'Finished';
    stateBadge.style.borderColor = 'var(--green)';
    stateBadge.style.background = 'linear-gradient(180deg, var(--green), #166534)';
  }

  // FR-012: Next Event Display - Show at top when session is active
  if (status.status !== 'idle' && status.next_event_minutes > 0) {
    nextEventDisplay.classList.add('active');
    nextEventDisplay.textContent = `Next Event: ${status.next_event}`;
  } else {
    nextEventDisplay.classList.remove('active');
    nextEventDisplay.textContent = '';
  }

  // FR-004: RTT format - Show as H:M:S or just minutes for small values
  if (status.remaining_seconds >= 3600) {
    const hoursStr = Math.floor(status.remaining_seconds / 3600).toString().padStart(2, '0');
    const minsStr = String(Math.floor((status.remaining_seconds % 3600) / 60)).padStart(2, '0');
    rttDisplay.textContent = `${hoursStr}:${minsStr} remaining`;
    rttSeconds.textContent = `(${Math.floor(status.remaining_seconds)}s)`;
  } else {
    rttDisplay.textContent = String(status.remaining_minutes ?? Math.floor(status.remaining_seconds / 60)).padStart(2, '0') + ' min';
    rttSeconds.textContent = status.remaining_seconds < 3600 ? `(${Math.floor(status.remaining_seconds)}s)` : '';
  }

  // FR-005: Next Event countdown format - MM:SS remaining (not just minutes)
  if (status.next_event_minutes > 0) {
    nextCountdownMin.textContent = status.next_event_minutes;
    const halfTimeSec = status.half_time_remaining_seconds || 0;
    const totalMin = Math.floor(halfTimeSec / 60);
    const minutesStr = String(totalMin).padStart(2, '0');
    const secondsStr = String(Math.floor((halfTimeSec % 60) / 1)).padStart(2, '0');
    nextCountdownExact.textContent = `${minutesStr}:${secondsStr} remaining`;
  } else {
    nextCountdownMin.textContent = '—';
    nextCountdownExact.textContent = '—:— remaining';
  }

  // Update system time (London timezone)
  const londonZone = new Intl.DateTimeFormat('en-GB', { timeZone: 'Europe/London' });
  const now = new Date();
  systemTime.textContent = now.toLocaleTimeString('en-GB', { 
    timeZone: 'Europe/London', 
    hour12: false, 
    hour: '2-digit', 
    minute: '2-digit' 
  });

  // FR-011: Hide controls when session is not idle
  if (status.status !== 'idle') {
    controlsSection.classList.add('hidden-controls');
  } else {
    controlsSection.classList.remove('hidden-controls');
  }

  // Update session info based on state
  if (status.status === 'idle') {
    sessionInfo.textContent = 'Ready to Start';
    sessionDetails.textContent = 'Enter treatment time above and press Start';
  } else if (status.status === 'running') {
    sessionInfo.textContent = 'Treatment In Progress';
    const elapsedMin = Math.floor(status.elapsed_seconds / 60);
    sessionDetails.textContent = `Elapsed Time: ${elapsedMin} min`;
  } else if (status.status === 'paused') {
    sessionInfo.textContent = 'Treatment Paused';
    const elapsedMin = Math.floor(status.elapsed_seconds / 60);
    sessionDetails.textContent = `Paused after: ${elapsedMin} min`;
  } else if (status.status === 'finished') {
    sessionInfo.textContent = 'Treatment Completed';
    const totalHours = Math.floor(status.elapsed_seconds / 3600);
    const totalMins = String(Math.floor((status.elapsed_seconds % 3600) / 60)).padStart(2, '0');
    sessionDetails.textContent = `Total Duration: ${totalHours}h ${totalMins}m`;
  }

  // Enable/disable buttons based on state
  startBtn.disabled = status.status !== 'idle';
  pauseBtn.disabled = !(status.status === 'running');
  resumeBtn.disabled = !(status.status === 'paused');
}

