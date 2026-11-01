// Listens for htmx HX-Trigger events and renders them as toast
// notifications. Handlers respond with a header such as:
//
//   HX-Trigger: {"showToast":{"message":"Person added","level":"success"}}
//
// htmx dispatches "showToast" on the element that triggered the request,
// which bubbles up to document.body.
(function () {
	var DISPLAY_MS = 3000;

	function showToast(message, level) {
		var container = document.getElementById("toast-container");
		if (!container || !message) {
			return;
		}

		var toast = document.createElement("div");
		toast.className = "toast toast-" + (level || "info");
		toast.setAttribute("role", "status");
		toast.textContent = message;
		container.appendChild(toast);

		requestAnimationFrame(function () {
			toast.classList.add("toast-visible");
		});

		setTimeout(function () {
			toast.classList.remove("toast-visible");
			toast.addEventListener(
				"transitionend",
				function () {
					toast.remove();
				},
				{ once: true }
			);
		}, DISPLAY_MS);
	}

	document.addEventListener("showToast", function (evt) {
		var detail = evt.detail || {};
		showToast(detail.message, detail.level);
	});
})();
