// <theme-switch> changes the colors without loading the page again, so the
// user keeps the selected answer and the place in the text.
//
// Without JavaScript its buttons submit the form, and the server does the same.
class ThemeSwitch extends HTMLElement {
  connectedCallback() {
    this.addEventListener("click", (event) => {
      const button = event.target.closest("button");
      if (!button) {
        return;
      }
      event.preventDefault(); // do not submit the form
      document.documentElement.dataset.theme = button.value;
      this.querySelector(`button:not([value="${button.value}"])`).focus(); // the other one is hidden now

      // The server remembers the choice in a cookie. Its answer is a redirect
      // to a page that is not needed here.
      fetch(button.formAction, {
        method: "POST",
        body: new URLSearchParams({ theme: button.value }),
        redirect: "manual",
      });
    });
  }
}

customElements.define("theme-switch", ThemeSwitch);
