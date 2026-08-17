function bindSidebarToggle() {
	var toggle = document.getElementById("sidebar-toggle");
	var sidebar = document.getElementById("sidebar");
	if (!toggle || !sidebar || toggle.dataset.bound) return;
	toggle.dataset.bound = "true";
	toggle.addEventListener("click", function () {
		sidebar.classList.toggle("open");
	});
}

document.body.addEventListener("htmx:load", bindSidebarToggle);
