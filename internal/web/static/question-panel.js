// <question-panel> wraps the <details> with the boxes of all questions and
// decides whether it starts open.
//
// On a wide screen it is open until the user hides it, and that choice is
// remembered. On a phone it would cover the question, so it always starts
// closed: choosing a box loads the next page, which closes it again.
//
// Without JavaScript it starts closed everywhere and still works.
const wideScreen = matchMedia("(min-width: 40rem)");
const storageKey = "question-panel";

class QuestionPanel extends HTMLElement {
  // Runs when the element appears, also when HTMX inserts it.
  connectedCallback() {
    const details = this.querySelector("details");
    details.open = wideScreen.matches && localStorage.getItem(storageKey) !== "hidden";
    details.addEventListener("toggle", () => this.showCurrent());

    // The click comes before the change, so "open" still has the old value.
    this.querySelector("summary").addEventListener("click", () => {
      if (wideScreen.matches) {
        localStorage.setItem(storageKey, details.open ? "hidden" : "shown");
      }
    });
  }

  // Scrolls the list, but not the page, to the box of the current question.
  showCurrent() {
    const list = this.querySelector("nav");
    const box = this.querySelector("[aria-current]");
    if (box) {
      list.scrollTop += box.getBoundingClientRect().top - list.getBoundingClientRect().top - list.clientHeight / 2;
    }
  }
}

customElements.define("question-panel", QuestionPanel);
