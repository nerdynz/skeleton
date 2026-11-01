// Keeps the login code input to digits, and submits the form as soon as the
// whole code is there (typed, pasted, or autofilled from the email). Uses
// event delegation because the code step is swapped in by htmx.
(function () {
	document.addEventListener("input", function (evt) {
		var input = evt.target;
		if (!input.matches || !input.matches("[data-code-length]")) {
			return;
		}
		var length = parseInt(input.dataset.codeLength, 10);
		input.value = input.value.replace(/\D/g, "").slice(0, length);
		if (input.value.length === length && input.form) {
			input.form.requestSubmit();
		}
	});
})();
