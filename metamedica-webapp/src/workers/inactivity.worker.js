// src/workers/inactivity.worker.js

const INACTIVITY_TIMEOUT = 15 * 60 * 1000; // 15 minutes
let inactivityTimer = null;

/**
 * Starts the inactivity timer. If it expires, sends a message to the main thread.
 */
function startTimer() {
  inactivityTimer = setTimeout(() => {
    self.postMessage('INACTIVITY_DETECTED');
  }, INACTIVITY_TIMEOUT);
}

/**
 * Resets the inactivity timer.
 */
function resetTimer() {
  if (inactivityTimer) {
    clearTimeout(inactivityTimer);
  }
  startTimer();
}

/**
 * Handles incoming messages from the main thread.
 */
self.onmessage = (event) => {
  switch (event.data) {
    case 'RESET_TIMER':
      resetTimer();
      break;
    case 'TERMINATE':
      if (inactivityTimer) {
        clearTimeout(inactivityTimer);
      }
      self.close(); // Terminates the worker
      break;
  }
};

// Initial start of the timer when the worker is created
startTimer();
