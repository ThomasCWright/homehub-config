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
  // Update body class based on timer state
  const body = document.body;
  if (status.status === 'idle') {
    body.classList.remove('running', 'paused', 'finished');
    body.classList.add('idle');
    if (stateBadge) stateBadge.textContent = 'Idle';
  } else if (status.status === 'running') {
    body.classList.remove('idle', 'paused', 'finished');
    body.classList.add('running');
    if (stateBadge) stateBadge.textContent = status.status;
  } else if (status.status === 'paused') {
    body.classList.remove('idle', 'running', 'finished');
    body.classList.add('paused');
    if (stateBadge) stateBadge.textContent = status.status;
  } else if (status.status === 'finished') {
    body.classList.remove('idle', 'running', 'paused');
    body.classList.add('finished');
    if (stateBadge) stateBadge.textContent = status.status;
  }

  // FR-012: Next Event Display - Single container shown at top when in progress
  const nextEventContainer = document.getElementById('nextEventContainer');
  const nextEventLabel = document.getElementById('nextEventLabel');
  const nextEventValue = document.getElementById('nextEventValue');
  const nextCountdownMin = document.getElementById('nextCountdownMin');
  const nextCountdownExact = document.getElementById('nextCountdownExact');
  const nextEventTime = document.getElementById('nextEventTime');

  // Show/Hide Next Event container (FR-012: shown at top when in progress)
  if (status.status !== 'idle' && status.next_event_minutes > 0) {
    if (nextEventContainer) {
      nextEventContainer.classList.remove('hidden-controls');
    }
    
    // FR-005: Determine Next Event based on RTT vs TTT/2 threshold
    const rttMins = Math.floor(status.remaining_seconds / 60);
    const halfTimeThreshold = Math.floor(11700 / 2 / 60); // 97.5 min
    
    if (status.next_event === 'Half Time' || rttMins > halfTimeThreshold) {
      nextEventLabel.textContent = 'Half Time';
      nextEventValue.textContent = `${status.next_event_minutes} min`;
      
      // FR-003: Wall-clock time of Next Event
      const now = new Date();
      const elapsedSecs = parseInt(status.elapsed_seconds);
      const halfTimeRemaining = 5760; // 96 minutes in seconds (TTT/2 - 1.5 min buffer)
      const nextEventDate = new Date(now.getTime() + (halfTimeRemaining - elapsedSecs) * 1000);
      const londonZone = new Intl.DateTimeFormat('en-GB', { 
        timeZone: 'Europe/London', 
        hour: '2-digit', 
        minute: '2-digit' 
      });
      nextEventTime.textContent = londonZone.format(nextEventDate);
    } else {
      nextEventLabel.textContent = 'Finish';
      nextEventValue.textContent = `${status.next_event_minutes} min`;
      
      // FR-003: Wall-clock time of Finish event
      const now = new Date();
      const elapsedSecs = parseInt(status.elapsed_seconds);
      const finishTimeRemaining = status.remaining_seconds + 60; // 1 minute buffer
      const nextEventDate = new Date(now.getTime() + finishTimeRemaining * 1000);
      const londonZone = new Intl.DateTimeFormat('en-GB', { 
        timeZone: 'Europe/London', 
        hour: '2-digit', 
        minute: '2-digit' 
      });
      nextEventTime.textContent = londonZone.format(nextEventDate);
    }

    // FR-002, FR-003: Display countdown to Next Event
    if (nextCountdownMin) {
      nextCountdownMin.textContent = `${status.next_event_minutes} min`;
      
      // Calculate exact remaining seconds for this event
      const elapsedSecs = parseInt(status.elapsed_seconds || 0);
      let halfTimeRemainingSecs = 0;
      if (status.next_event === 'Half Time') {
        halfTimeRemainingSecs = status.half_time_remaining_seconds || 5760 - elapsedSecs; // 96 min = 5760 sec
      } else {
        halfTimeRemainingSecs = status.remaining_seconds + 60; // Finish event buffer
      }
      
      const totalMin = Math.floor(halfTimeRemainingSecs / 60);
      const minutesStr = String(Math.floor(totalMin)).padStart(2, '0');
      const secondsStr = String(Math.floor((halfTimeRemainingSecs % 60) / 1)).padStart(2, '0'); // Always show :XX format
      if (nextCountdownExact) {
        nextCountdownExact.textContent = `${minutesStr}:${secondsStr} remaining`;
      }
    }
  } else {
    if (nextEventContainer) {
      nextEventContainer.classList.add('hidden-controls');
    }
    if (nextEventLabel) nextEventLabel.textContent = '—';
    if (nextEventValue) nextEventValue.textContent = '—';
    if (nextCountdownMin) nextCountdownMin.textContent = '— min';
    if (nextCountdownExact) nextCountdownExact.textContent = '—:— remaining';
    if (nextEventTime) nextEventTime.textContent = '—';
  }

  // FR-006: End Warning Banner - Active when remaining_seconds <= 900 (15 minutes)
  if (status.remaining_seconds <= 900 && status.status !== 'idle') {
    endWarningBanner.classList.remove('warning-banner-hidden');
    endWarningBanner.textContent = `⚠️ END WARNING: ${Math.floor(status.remaining_seconds / 60)} minutes remaining - treatment finishing soon`;
  } else if (status.status === 'idle' || !endWarningBanner) {
    // Hide warning banner when idle or if element doesn't exist
    if (endWarningBanner) endWarningBanner.classList.add('warning-banner-hidden');
    if (endWarningBanner) endWarningBanner.textContent = '';
  }

  // FR-004: RTT format - Show as H:M:S or just minutes for small values
  if (status.status === 'idle') {
    if (rttDisplay) rttDisplay.textContent = `${status.hours}h ${status.minutes}m`;
    if (rttSeconds) rttSeconds.textContent = `(Total: ${Math.floor(status.total_seconds)}s)`;
  } else if (status.remaining_seconds >= 3600) {
    const hoursStr = Math.floor(status.remaining_seconds / 3600).toString().padStart(2, '0');
    const minsStr = String(Math.floor((status.remaining_seconds % 3600) / 60)).padStart(2, '0');
    if (rttDisplay) rttDisplay.textContent = `${hoursStr}:${minsStr} remaining`;
    if (rttSeconds) rttSeconds.textContent = `(${Math.floor(status.remaining_seconds)}s)`;
  } else {
    const minsStr = String(Math.floor(status.remaining_seconds / 60)).padStart(2, '0');
    if (rttDisplay) rttDisplay.textContent = `${minsStr} min ${Math.floor(status.remaining_seconds % 60).toString().padStart(2, '0')}s`;
    if (rttSeconds) rttSeconds.textContent = '';
  }

  // FR-003: System Time (London timezone)
  if (systemTime) {
    const now = new Date();
    systemTime.textContent = now.toLocaleTimeString('en-GB', { 
      timeZone: 'Europe/London', 
      hour: '2-digit', 
      minute: '2-digit' 
    });
  }

  // Session info updates
  if (status.status === 'idle') {
    if (sessionInfo) {
      sessionInfo.textContent = 'Ready to Start';
      sessionDetails.textContent = 'Enter treatment time above and press Start';
    }
  } else if (status.status === 'running') {
    if (sessionInfo) {
      sessionInfo.textContent = 'Treatment In Progress';
      const elapsedMin = Math.floor(status.elapsed_seconds / 60);
      if (elapsedDisplay) {
        elapsedDisplay.textContent = `${Math.floor(status.elapsed_seconds / 3600)}h ${String(Math.floor((status.elapsed_seconds % 3600) / 60)).padStart(2, '0')}m`;
      }
      sessionDetails.textContent = `Elapsed Time: ${elapsedMin} min | Total Treatment: ${Math.floor(status.total_seconds / 3600)}h ${String(Math.floor((status.total_seconds % 3600) / 60)).padStart(2, '0')}m`;
    }
  } else if (status.status === 'paused') {
    if (sessionInfo) {
      sessionInfo.textContent = 'Treatment Paused';
      const elapsedMin = Math.floor(status.elapsed_seconds / 60);
      if (elapsedDisplay) {
        elapsedDisplay.textContent = `${Math.floor(status.elapsed_seconds / 3600)}h ${String(Math.floor((status.elapsed_seconds % 3600) / 60)).padStart(2, '0')}m`;
      }
      sessionDetails.textContent = `Paused after: ${elapsedMin} min | Accumulated pause: ${status.accumulated_paused_seconds || 0}s`;
    }
  } else if (status.status === 'finished') {
    if (sessionInfo) {
      sessionInfo.textContent = 'Treatment Completed';
      const totalHours = Math.floor(status.elapsed_seconds / 3600);
      const totalMins = String(Math.floor((status.elapsed_seconds % 3600) / 60)).padStart(2, '0');
      if (elapsedDisplay) elapsedDisplay.textContent = `${totalHours}h ${totalMins}m`;
      sessionDetails.textContent = 'Treatment completed successfully';
    }
  }

  // FR-011: Hide controls when session is not idle
  const controlsSection = document.getElementById('controlsSection');
  if (status.status !== 'idle') {
    if (controlsSection) controlsSection.classList.add('hidden-controls');
  } else {
    if (controlsSection) controlsSection.classList.remove('hidden-controls');
  }

  // Enable/disable buttons based on state
  if (startBtn) startBtn.disabled = status.status !== 'idle';
  if (pauseBtn) pauseBtn.disabled = !(status.status === 'running');
  if (resumeBtn) resumeBtn.disabled = !(status.status === 'paused');
}

