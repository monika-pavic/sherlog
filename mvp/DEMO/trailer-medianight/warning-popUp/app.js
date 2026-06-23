const warningOverlay = document.querySelector("#warningOverlay");
const warningButton = document.querySelector("#warningButton");

warningButton.addEventListener("click", () => {
  warningOverlay.classList.remove("is-hidden");
});
