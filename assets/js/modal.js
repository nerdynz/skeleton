// Drives Pico CSS's <dialog>-based modal component (assets/scss/pico/components/_modal.scss),
// adapted from Pico's documented modal snippet (https://picocss.com/docs/modal).
// Content is swapped into the dialog by htmx (see #person-modal-content in
// layout.templ); this file only owns opening/closing and the animation classes.
(function () {
  var OPEN_CLASS = "modal-is-open";
  var OPENING_CLASS = "modal-is-opening";
  var CLOSING_CLASS = "modal-is-closing";
  var ANIMATION_DURATION = 400; // ms, matches the scss animation timings

  var visibleModal = null;
  var closeEvtListener = null;

  window.openModal = function (focusInputId) {
    var modal = document.getElementById("modal");
    if (!modal || modal.open) {
      return;
    }
    var html = document.documentElement;
    html.classList.add(OPEN_CLASS, OPENING_CLASS);
    setTimeout(function () {
      visibleModal = modal;
      html.classList.remove(OPENING_CLASS);
      if (focusInputId) {
        document.getElementById(focusInputId).focus();
      }
    }, ANIMATION_DURATION);
    modal.showModal();

    // Intercept the dialog's native "cancel" event (fired on Escape) so the
    // close is animated instead of the browser closing it instantly. Deferred
    // because this script loads in <head>, before the dialog exists in <body>.
    closeEvtListener = modal.addEventListener("cancel", function (evt) {
      evt.preventDefault();
      closeModal(evt.target);
    });
  };

  window.closeModal = function () {
    var modal = document.getElementById("modal");
    if (!modal || !modal.open) {
      return;
    }
    visibleModal = null;
    var html = document.documentElement;
    html.classList.add(CLOSING_CLASS);
    setTimeout(function () {
      html.classList.remove(CLOSING_CLASS, OPEN_CLASS);
      modal.close();
    }, ANIMATION_DURATION);

    if (closeEvtListener) {
      modal.removeEventListener("cancel", closeEvtListener);
      closeEvtListener = null;
    }
  };

  document.addEventListener("click", function (evt) {
    if (!visibleModal) {
      return;
    }
    var content = visibleModal.querySelector("article");
    if (content && !content.contains(evt.target)) {
      closeModal(visibleModal);
    }
  });
})();
