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

  // Poll for timer updates every 3 seconds
  setInterval(async () => {
    const status = await api.status();
    updateUI(status);
  }, 3000);
});

function updateUI(status) {
  const stateBadge = document.getElementById('stateBadge');
  const alertBanner = document.getElementById('alertBanner');
  const nextEvent = document.getElementById('nextEvent');
  const rttDisplay = document.getElementById('rttDisplay');
  const rttSeconds = document.getElementById('rttSeconds');
  const nextCountdownMin = document.getElementById('nextCountdownMin');
  const nextCountdownExact = document.getElementById('nextCountdownExact');
  const systemTime = document.getElementById('systemTime');
  const sessionInfo = document.getElementById('sessionInfo');
  const sessionDetails = document.getElementById('sessionDetails');

  // Update state badge
  stateBadge.className = 'state-badge';
  if (status.status === 'idle') {
    stateBadge.classList.add('state-idle');
    stateBadge.textContent = 'Idle';
  } else if (status.status === 'running') {
    stateBadge.classList.add('state-running');
    stateBadge.style.borderColor = 'var(--accent)';
    stateBadge.textContent = 'Running';
  } else if (status.status === 'paused') {
    stateBadge.classList.add('state-paused');
    stateBadge.style.borderColor = 'var(--amber)';
    stateBadge.textContent = 'Paused';
  } else if (status.status === 'finished') {
    stateBadge.classList.add('state-finished');
    stateBadge.style.borderColor = 'var(--green)';
    stateBadge.textContent = 'Finished';
  }

  // Update alert banner
  if (status.next_event_minutes > 0) {
    alertBanner.innerHTML = `<div style="background:var(--card);padding:1rem;border-left:6px solid var(--amber);margin-bottom:1.5rem;">
      <strong>⚠️ Upcoming Event:</strong> ${status.next_event} in ${status.next_event_minutes} minutes at ${status.next_event_time}
    </div>`;
  } else {
    alertBanner.innerHTML = '';
  }

  // Update Remaining Treatment Time (RTT)
  const hoursStr = Math.floor(status.remaining_seconds / 3600).toString().padStart(2, '0');
  const minsStr = ((status.remaining_seconds % 3600) / 60).toFixed(0).padStart(2, '0');
  rttDisplay.textContent = `${hoursStr}h ${minsStr}m`;

  // Update Next Event Countdown
  if (status.next_event_minutes > 0) {
    nextCountdownMin.textContent = status.next_event_minutes;
    nextCountdownExact.textContent = `${Math.ceil(status.half_time_remaining_seconds / 60)}:${String(Math.floor((status.half_time_remaining_seconds % 60) / 1)).padStart(2, '0')} remaining`;
  } else {
    nextCountdownMin.textContent = '—';
    nextCountdownExact.textContent = '—:— remaining';
  }

  // Update system time
  const now = new Date();
  systemTime.textContent = now.toLocaleTimeString('en-GB', { hour12: false, hour: '2-digit', minute: '2-digit' });

  // Update session info based on state
  if (status.status === 'idle') {
    sessionInfo.textContent = 'Ready to start';
    sessionDetails.textContent = 'Enter treatment time above and press Start';
  } else if (status.status === 'running') {
    sessionInfo.textContent = 'Treatment in Progress';
    sessionDetails.textContent = `Elapsed: ${Math.floor(status.elapsed_seconds / 60)} min`;
  } else if (status.status === 'finished') {
    sessionInfo.textContent = 'Treatment Completed';
    sessionDetails.textContent = `Total duration: ${Math.floor(status.elapsed_seconds / 3600)}h ${((status.elapsed_seconds % 3600) / 60).toFixed(0)}m`;
  }

  // Enable/disable buttons based on state
  startBtn.disabled = status.status !== 'idle';
  pauseBtn.disabled = !(status.status === 'running');
  resumeBtn.disabled = !(status.status === 'paused');
}

