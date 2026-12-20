// Ported from src/components/common/ImageCollage.astro <script>.
// Idempotent: safe to include once per collage instance.
(function () {
	if (window.__collageInit) return;
	window.__collageInit = true;

	document.addEventListener('DOMContentLoaded', function () {
		var isMobile = function () { return window.innerWidth <= 768; };

		var collageItems = document.querySelectorAll('.collage-item');
		var overlay = document.getElementById('collage-overlay');
		var expandedImage = document.getElementById('expanded-image');
		var lastFocused = null;

		var closeOverlay = function () {
			if (!overlay) return;
			overlay.classList.remove('active');
			setTimeout(function () {
				if (expandedImage) expandedImage.src = '';
			}, 300);
			if (lastFocused) lastFocused.focus();
			lastFocused = null;
		};

		collageItems.forEach(function (item) {
			item.addEventListener('click', function () {
				if (isMobile()) return;
				var img = item.querySelector('img');
				if (img && overlay && expandedImage) {
					lastFocused = item;
					expandedImage.src = img.src;
					expandedImage.alt = img.alt;
					overlay.classList.add('active');
					overlay.focus();
				}
			});
		});

		if (overlay) overlay.addEventListener('click', closeOverlay);

		document.addEventListener('keydown', function (e) {
			if (e.key === 'Escape' && overlay && overlay.classList.contains('active')) {
				closeOverlay();
			}
		});
	});
})();
