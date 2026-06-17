const loginForm = document.querySelector("#loginForm");
const welcomeView = document.querySelector("#welcomeView");
const logoutButton = document.querySelector("#logoutButton");

loginForm.addEventListener("submit", (event) => {
  event.preventDefault();
  loginForm.hidden = true;
  welcomeView.hidden = false;
});

logoutButton.addEventListener("click", () => {
  loginForm.reset();
  welcomeView.hidden = true;
  loginForm.hidden = false;
});
