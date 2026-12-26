// <exam-timer seconds="90" href="/sessions/1"> counts down and then opens href.
//
// This is only a display: the server enforces the deadline. Without
// JavaScript, the page shows the time left when it was loaded.
class ExamTimer extends HTMLElement {
  // Runs when the element appears, also when HTMX inserts it.
  connectedCallback() {
    // Measuring against the clock stays right when the browser slows down
    // timers in background tabs. Counting ticks would not.
    this.end = Date.now() + Number(this.getAttribute("seconds")) * 1000;
    this.interval = setInterval(() => this.update(), 250);
    this.update();
  }

  disconnectedCallback() {
    clearInterval(this.interval);
  }

  update() {
    const left = Math.max(0, Math.ceil((this.end - Date.now()) / 1000));
    this.textContent = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}`;
    this.classList.toggle("urgent", left <= 60);
    if (left === 0) {
      clearInterval(this.interval);
      location.assign(this.getAttribute("href"));
    }
  }
}

customElements.define("exam-timer", ExamTimer);
