// Ported from src/components/blog/Diagram.astro <script> (TypeScript types
// stripped). Idempotent: safe to include once per diagram instance.
(function () {
	if (window.__diagramInit) return;
	window.__diagramInit = true;

	var MIN_SCALE = 1;
	var MAX_SCALE = 5;
	var ZOOM_STEP = 0.15;
	var WHEEL_FACTOR = 0.001;
	var DRAG_THRESHOLD = 5;

	document.querySelectorAll('[data-diagram-id]').forEach(function (container) {
		var id = container.dataset.diagramId;
		var overlay = document.querySelector('[data-diagram-overlay="' + id + '"]');
		if (!overlay) return;

		var preview = container.querySelector('.diagram-preview');
		var viewport = overlay.querySelector('.diagram-viewport');
		var viewportImg = viewport.querySelector('img');
		var zoomOutBtn = overlay.querySelector('[data-action="zoom-out"]');

		var state = {
			scale: 1,
			translateX: 0,
			translateY: 0,
			isDragging: false,
			dragMoved: false,
			startX: 0,
			startY: 0,
			initialPinchDistance: 0,
			initialScale: 1,
		};

		function applyTransform() {
			viewportImg.style.transform =
				'translate(' + state.translateX + 'px, ' + state.translateY + 'px) scale(' + state.scale + ')';
			viewport.style.cursor = state.scale >= 1.001
				? (state.isDragging ? 'grabbing' : 'grab')
				: 'default';
			zoomOutBtn.disabled = state.scale <= MIN_SCALE;
		}

		function reset() {
			state.scale = 1;
			state.translateX = 0;
			state.translateY = 0;
			applyTransform();
		}

		var closeBtn = overlay.querySelector('[data-action="close"]');

		function open() {
			overlay.classList.add('active');
			document.body.style.overflow = 'hidden';
			closeBtn.focus();
		}

		function close() {
			overlay.classList.remove('active');
			document.body.style.overflow = '';
			setTimeout(reset, 300);
			preview.focus();
		}

		function zoomAt(x, y, delta) {
			var newScale = Math.min(MAX_SCALE, Math.max(MIN_SCALE, state.scale + delta));
			var ratio = newScale / state.scale;
			state.translateX = x - (x - state.translateX) * ratio;
			state.translateY = y - (y - state.translateY) * ratio;
			state.scale = newScale;
			applyTransform();
		}

		function zoomCenter(delta) {
			var rect = viewport.getBoundingClientRect();
			zoomAt(rect.width / 2, rect.height / 2, delta);
		}

		overlay._diagramClose = close;
		overlay._diagramZoomCenter = zoomCenter;

		preview.addEventListener('click', open);
		preview.addEventListener('keydown', function (e) {
			if (e.key === 'Enter' || e.key === ' ') {
				e.preventDefault();
				open();
			}
		});

		overlay.querySelector('[data-action="close"]').addEventListener('click', close);

		overlay.addEventListener('click', function (e) {
			if (state.dragMoved) return;
			if (e.target === overlay || e.target === viewport) close();
		});

		overlay.querySelector('[data-action="zoom-in"]').addEventListener('click', function (e) {
			e.stopPropagation();
			zoomCenter(ZOOM_STEP);
		});
		overlay.querySelector('[data-action="zoom-out"]').addEventListener('click', function (e) {
			e.stopPropagation();
			zoomCenter(-ZOOM_STEP);
		});
		overlay.querySelector('[data-action="reset"]').addEventListener('click', function (e) {
			e.stopPropagation();
			reset();
		});

		viewport.addEventListener('wheel', function (e) {
			e.preventDefault();
			var rect = viewport.getBoundingClientRect();
			var x = e.clientX - rect.left;
			var y = e.clientY - rect.top;
			var delta = -e.deltaY * WHEEL_FACTOR * state.scale;
			zoomAt(x, y, delta);
		}, { passive: false });

		viewport.addEventListener('mousedown', function (e) {
			if (state.scale < 1.001) return;
			state.isDragging = true;
			state.dragMoved = false;
			state.startX = e.clientX - state.translateX;
			state.startY = e.clientY - state.translateY;
			viewport.style.cursor = 'grabbing';
		});

		window.addEventListener('mousemove', function (e) {
			if (!state.isDragging) return;
			var dx = e.clientX - state.startX;
			var dy = e.clientY - state.startY;
			if (Math.abs(dx - state.translateX) > DRAG_THRESHOLD || Math.abs(dy - state.translateY) > DRAG_THRESHOLD) {
				state.dragMoved = true;
			}
			state.translateX = dx;
			state.translateY = dy;
			applyTransform();
		});

		window.addEventListener('mouseup', function () {
			if (!state.isDragging) return;
			state.isDragging = false;
			applyTransform();
			setTimeout(function () { state.dragMoved = false; }, 0);
		});

		function getTouchDistance(t1, t2) {
			return Math.hypot(t2.clientX - t1.clientX, t2.clientY - t1.clientY);
		}

		viewport.addEventListener('touchstart', function (e) {
			if (e.touches.length === 2) {
				e.preventDefault();
				state.initialPinchDistance = getTouchDistance(e.touches[0], e.touches[1]);
				state.initialScale = state.scale;
			} else if (e.touches.length === 1 && state.scale >= 1.001) {
				state.isDragging = true;
				state.dragMoved = false;
				state.startX = e.touches[0].clientX - state.translateX;
				state.startY = e.touches[0].clientY - state.translateY;
			}
		}, { passive: false });

		viewport.addEventListener('touchmove', function (e) {
			if (e.touches.length === 2) {
				e.preventDefault();
				var dist = getTouchDistance(e.touches[0], e.touches[1]);
				var newScale = Math.min(MAX_SCALE, Math.max(MIN_SCALE, state.initialScale * (dist / state.initialPinchDistance)));
				var rect = viewport.getBoundingClientRect();
				var midX = (e.touches[0].clientX + e.touches[1].clientX) / 2 - rect.left;
				var midY = (e.touches[0].clientY + e.touches[1].clientY) / 2 - rect.top;
				var ratio = newScale / state.scale;
				state.translateX = midX - (midX - state.translateX) * ratio;
				state.translateY = midY - (midY - state.translateY) * ratio;
				state.scale = newScale;
				applyTransform();
			} else if (e.touches.length === 1 && state.isDragging) {
				e.preventDefault();
				state.dragMoved = true;
				state.translateX = e.touches[0].clientX - state.startX;
				state.translateY = e.touches[0].clientY - state.startY;
				applyTransform();
			}
		}, { passive: false });

		viewport.addEventListener('touchend', function () {
			state.isDragging = false;
			setTimeout(function () { state.dragMoved = false; }, 0);
		});
	});

	document.addEventListener('keydown', function (e) {
		var active = document.querySelector('.diagram-overlay.active');
		if (!active) return;
		if (e.key === 'Escape') {
			active._diagramClose();
		} else if (e.key === '+' || e.key === '=') {
			active._diagramZoomCenter(0.15);
		} else if (e.key === '-') {
			active._diagramZoomCenter(-0.15);
		}
	});
})();
