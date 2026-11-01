// htmx.config.transitions = true;

(function () {
  window.swapNavLink = function(ev) {
    document.querySelectorAll('.nav-link').forEach(function(link) {
      link.classList.remove('is-active');
    });
    var link = ev.target.closest('a')
    if (link) {
      link.classList.add('is-active')
    }
  }
})();
