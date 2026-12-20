// Ported from src/pages/murmurations.astro + src/components/page/Murmurations.astro
// <script> blocks (TypeScript types stripped): the boids canvas simulation,
// the "Starlings in Winter" poem cues over the audio, and the info panel.
// Idempotent: safe to include once per page.
(function () {
	if (window.__murmurationsInit) return;
	window.__murmurationsInit = true;

	// --- boids simulation -------------------------------------------------

	var canvas = document.getElementById('murmurations-canvas');
	var ctx = canvas.getContext('2d');

	var W, H;
	var DPR = Math.min(window.devicePixelRatio || 1, 2);

	function viewportSize() {
		var vv = window.visualViewport;
		return {
			w: vv ? vv.width : window.innerWidth,
			h: vv ? vv.height : window.innerHeight,
		};
	}

	function resize() {
		var size = viewportSize();
		W = size.w;
		H = size.h;
		canvas.width = W * DPR;
		canvas.height = H * DPR;
		canvas.style.width = W + 'px';
		canvas.style.height = H + 'px';
		ctx.setTransform(DPR, 0, 0, DPR, 0, 0);
		ctx.lineCap = 'round';
		ctx.strokeStyle = 'rgba(245, 243, 238, 0.78)';
		ctx.lineWidth = 1.4;
	}
	resize();
	window.addEventListener('resize', resize);
	window.addEventListener('orientationchange', resize);
	if (window.visualViewport) {
		window.visualViewport.addEventListener('resize', resize);
	}

	var TOPOLOGICAL_K = 7;
	var PERCEPTION = 70;
	var SEP_RANGE = 14;
	var MAX_SPEED = 3.4;
	var MIN_SPEED = 2.2;
	var MAX_FORCE = 0.12;

	var W_SEP = 1.8;
	var W_ALIGN = 1.4;
	var W_COH = 0.9;
	var W_ATTRACT = 0.06;
	var W_NOISE = 0.015;

	var COUNT = Math.min(420, Math.floor((W * H) / 3200));

	var attractor = {
		x: W / 2, y: H / 2,
		t: Math.random() * 1000,
		update: function () {
			this.t += 0.003;
			var cx = W / 2, cy = H / 2;
			var rx = W * 0.32, ry = H * 0.28;
			this.x = cx + Math.sin(this.t * 1.3) * rx + Math.cos(this.t * 0.7) * rx * 0.3;
			this.y = cy + Math.cos(this.t * 1.1) * ry + Math.sin(this.t * 1.7) * ry * 0.25;
		}
	};

	function Boid() {
		this.x = Math.random() * W;
		this.y = Math.random() * H;
		var a = Math.random() * Math.PI * 2;
		var s = MIN_SPEED + Math.random() * (MAX_SPEED - MIN_SPEED);
		this.vx = Math.cos(a) * s;
		this.vy = Math.sin(a) * s;
		this.ax = 0;
		this.ay = 0;
	}

	Boid.prototype.edges = function () {
		var m = 20;
		if (this.x < -m) this.x = W + m;
		else if (this.x > W + m) this.x = -m;
		if (this.y < -m) this.y = H + m;
		else if (this.y > H + m) this.y = -m;
	};

	Boid.prototype.flock = function (candidates) {
		var dists = [];
		for (var i = 0; i < candidates.length; i++) {
			var o = candidates[i];
			if (o === this) continue;
			var dx = o.x - this.x;
			var dy = o.y - this.y;
			var d2 = dx * dx + dy * dy;
			if (d2 < PERCEPTION * PERCEPTION && d2 > 0) {
				dists.push({ o: o, d2: d2, dx: dx, dy: dy });
			}
		}
		dists.sort(function (a, b) { return a.d2 - b.d2; });
		var k = Math.min(TOPOLOGICAL_K, dists.length);

		var alignX = 0, alignY = 0;
		var cohX = 0, cohY = 0;
		var sepX = 0, sepY = 0;
		var sepCount = 0;

		for (var i = 0; i < k; i++) {
			var d = dists[i];
			alignX += d.o.vx;
			alignY += d.o.vy;
			cohX += d.o.x;
			cohY += d.o.y;

			if (d.d2 < SEP_RANGE * SEP_RANGE) {
				var dist = Math.sqrt(d.d2);
				var f = 1 / (dist + 0.001);
				sepX -= (d.dx / dist) * f;
				sepY -= (d.dy / dist) * f;
				sepCount++;
			}
		}

		var fx = 0, fy = 0;

		if (k > 0) {
			alignX /= k; alignY /= k;
			var m = Math.hypot(alignX, alignY);
			if (m > 0) {
				alignX = alignX / m * MAX_SPEED - this.vx;
				alignY = alignY / m * MAX_SPEED - this.vy;
				var sm = Math.hypot(alignX, alignY);
				if (sm > MAX_FORCE) { alignX = alignX / sm * MAX_FORCE; alignY = alignY / sm * MAX_FORCE; }
				fx += alignX * W_ALIGN;
				fy += alignY * W_ALIGN;
			}

			cohX = cohX / k - this.x;
			cohY = cohY / k - this.y;
			var cm = Math.hypot(cohX, cohY);
			if (cm > 0) {
				cohX = cohX / cm * MAX_SPEED - this.vx;
				cohY = cohY / cm * MAX_SPEED - this.vy;
				var sm2 = Math.hypot(cohX, cohY);
				if (sm2 > MAX_FORCE) { cohX = cohX / sm2 * MAX_FORCE; cohY = cohY / sm2 * MAX_FORCE; }
				fx += cohX * W_COH;
				fy += cohY * W_COH;
			}
		}

		if (sepCount > 0) {
			var m2 = Math.hypot(sepX, sepY);
			if (m2 > 0) {
				sepX = sepX / m2 * MAX_SPEED - this.vx;
				sepY = sepY / m2 * MAX_SPEED - this.vy;
				var sm3 = Math.hypot(sepX, sepY);
				if (sm3 > MAX_FORCE * 2) { sepX = sepX / sm3 * MAX_FORCE * 2; sepY = sepY / sm3 * MAX_FORCE * 2; }
				fx += sepX * W_SEP;
				fy += sepY * W_SEP;
			}
		}

		var adx = attractor.x - this.x;
		var ady = attractor.y - this.y;
		var ad = Math.hypot(adx, ady);
		if (ad > 0) {
			fx += (adx / ad) * W_ATTRACT;
			fy += (ady / ad) * W_ATTRACT;
		}

		fx += (Math.random() - 0.5) * W_NOISE;
		fy += (Math.random() - 0.5) * W_NOISE;

		this.ax += fx;
		this.ay += fy;
	};

	Boid.prototype.update = function () {
		this.vx += this.ax;
		this.vy += this.ay;
		var sp = Math.hypot(this.vx, this.vy);
		if (sp > MAX_SPEED) {
			this.vx = this.vx / sp * MAX_SPEED;
			this.vy = this.vy / sp * MAX_SPEED;
		} else if (sp < MIN_SPEED && sp > 0) {
			this.vx = this.vx / sp * MIN_SPEED;
			this.vy = this.vy / sp * MIN_SPEED;
		}
		this.x += this.vx;
		this.y += this.vy;
		this.ax = 0;
		this.ay = 0;
	};

	Boid.prototype.draw = function () {
		var angle = Math.atan2(this.vy, this.vx);
		var cos = Math.cos(angle);
		var sin = Math.sin(angle);
		var len = 3.2;
		ctx.beginPath();
		ctx.moveTo(this.x - cos * len, this.y - sin * len);
		ctx.lineTo(this.x + cos * len * 0.6, this.y + sin * len * 0.6);
		ctx.stroke();
	};

	var boids = [];
	var cx0 = W / 2, cy0 = H / 2;
	for (var i = 0; i < COUNT; i++) {
		var b = new Boid();
		var r = Math.random() * Math.min(W, H) * 0.25;
		var a = Math.random() * Math.PI * 2;
		b.x = cx0 + Math.cos(a) * r;
		b.y = cy0 + Math.sin(a) * r;
		boids.push(b);
	}

	var cellSize = PERCEPTION;
	var grid = new Map();
	function buildGrid() {
		grid.clear();
		for (var i = 0; i < boids.length; i++) {
			var b = boids[i];
			var cx = Math.floor(b.x / cellSize);
			var cy = Math.floor(b.y / cellSize);
			var k = cx + ',' + cy;
			var arr = grid.get(k);
			if (!arr) { arr = []; grid.set(k, arr); }
			arr.push(b);
		}
	}
	function neighbors(b) {
		var cx = Math.floor(b.x / cellSize);
		var cy = Math.floor(b.y / cellSize);
		var out = [];
		for (var dx = -1; dx <= 1; dx++) {
			for (var dy = -1; dy <= 1; dy++) {
				var arr = grid.get((cx + dx) + ',' + (cy + dy));
				if (arr) for (var i = 0; i < arr.length; i++) out.push(arr[i]);
			}
		}
		return out;
	}

	function loop() {
		ctx.fillStyle = 'rgba(18, 17, 19, 0.55)';
		ctx.fillRect(0, 0, W, H);

		attractor.update();
		buildGrid();

		for (var i = 0; i < boids.length; i++) {
			boids[i].flock(neighbors(boids[i]));
		}
		for (var i = 0; i < boids.length; i++) {
			boids[i].update();
			boids[i].edges();
			boids[i].draw();
		}

		requestAnimationFrame(loop);
	}
	loop();

	// --- poem cues over the audio ------------------------------------------

	var audioBtn = document.getElementById('audio-btn');
	var audioEl = document.getElementById('murmuration-audio');
	var audioIcon = document.getElementById('audio-icon');
	var poemOverlay = document.getElementById('poem-overlay');

	// "Starlings in Winter" by Mary Oliver — read by Sean Bean.
	// Times in seconds from the start of /murmuration.mp3 (clip begins at 5:45 of source).
	var cues = [
		{ t: 13, line: "Starlings in Winter\nby Mary Oliver" },
		{ t: 18, line: "Chunky and noisy," },
		{ t: 20, line: "but with stars in their black feathers,\nthey spring from the telephone wire\nand instantly" },
		{ t: 27, line: "they are acrobats in the freezing wind.\nAnd now, in the theater of air,\nthey swing over buildings," },
		{ t: 36, line: "dipping and rising;\nthey float like one stippled star\nthat opens,\nbecomes for a moment fragmented," },
		{ t: 45, line: "then closes again;\nand you watch\nand you try\nbut you simply can't imagine" },
		{ t: 54, line: "how they do it\nwith no articulated instruction, no pause,\nonly the silent confirmation\nthat they are this notable thing," },
		{ t: 67, line: "this wheel of many parts, that can rise and spin\nover and over again,\nfull of gorgeous life." },
		{ t: 77, line: "Ah, world, what lessons you prepare for us,\neven in the leafless winter,\neven in the ashy city.\nI am thinking now\nof grief, and of getting past it;" },
		{ t: 92, line: "I feel my boots\ntrying to leave the ground,\nI feel my heart\npumping hard. I want" },
		{ t: 101, line: "to think again of dangerous and noble things.\nI want to be light and frolicsome.\nI want to be improbable beautiful and afraid of nothing,\nas though I had wings." },
	];

	var POEM_END_T = 118;
	var PLAY_SVG = '<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" class="h-4 w-4" viewBox="0 0 256 256"><path fill="currentColor" d="M231.36 116.19L87.28 28.06a14 14 0 0 0-14.18-.27A13.69 13.69 0 0 0 66 39.87v176.26a13.69 13.69 0 0 0 7.1 12.08a14 14 0 0 0 14.18-.27l144.08-88.13a13.82 13.82 0 0 0 0-23.62m-6.26 13.38L81 217.7a2 2 0 0 1-2.06 0a1.78 1.78 0 0 1-1-1.61V39.87a1.78 1.78 0 0 1 1-1.61A2.06 2.06 0 0 1 80 38a2 2 0 0 1 1 .31l144.1 88.12a1.82 1.82 0 0 1 0 3.14"/></svg>';
	var PAUSE_SVG = '<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" class="h-4 w-4" viewBox="0 0 256 256"><path fill="currentColor" d="M200 34h-40a14 14 0 0 0-14 14v160a14 14 0 0 0 14 14h40a14 14 0 0 0 14-14V48a14 14 0 0 0-14-14m2 174a2 2 0 0 1-2 2h-40a2 2 0 0 1-2-2V48a2 2 0 0 1 2-2h40a2 2 0 0 1 2 2ZM96 34H56a14 14 0 0 0-14 14v160a14 14 0 0 0 14 14h40a14 14 0 0 0 14-14V48a14 14 0 0 0-14-14m2 174a2 2 0 0 1-2 2H56a2 2 0 0 1-2-2V48a2 2 0 0 1 2-2h40a2 2 0 0 1 2 2Z"/></svg>';
	if (audioIcon) audioIcon.innerHTML = PLAY_SVG;

	var poemText = poemOverlay ? poemOverlay.firstElementChild : null;
	var lastCueIdx = -1;
	var swapTimer;
	var FADE_MS = 300;
	function renderCue(idx) {
		if (!poemOverlay || !poemText) return;
		if (idx === lastCueIdx) return;
		window.clearTimeout(swapTimer);
		var wasHidden = poemOverlay.classList.contains('hidden');
		poemText.classList.remove('opacity-100');
		poemText.classList.add('opacity-0');
		var swap = function () {
			if (idx < 0) {
				poemOverlay.classList.add('hidden');
				poemOverlay.classList.remove('flex');
				poemText.textContent = '';
			} else {
				poemText.textContent = cues[idx].line;
				poemOverlay.classList.remove('hidden');
				poemOverlay.classList.add('flex');
				requestAnimationFrame(function () {
					requestAnimationFrame(function () {
						poemText.classList.remove('opacity-0');
						poemText.classList.add('opacity-100');
					});
				});
			}
		};
		if (wasHidden) swap();
		else swapTimer = window.setTimeout(swap, FADE_MS);
		lastCueIdx = idx;
	}

	function updateCue() {
		if (!audioEl) return;
		var t = audioEl.currentTime;
		if (t >= POEM_END_T) {
			renderCue(-1);
			return;
		}
		var idx = -1;
		for (var i = 0; i < cues.length; i++) {
			if (cues[i].t <= t) idx = i;
			else break;
		}
		renderCue(idx);
	}

	function resetBtn() {
		if (!audioBtn || !audioIcon) return;
		audioIcon.innerHTML = PLAY_SVG;
		audioBtn.setAttribute('aria-pressed', 'false');
		audioBtn.setAttribute('aria-label', 'Play audio');
	}

	if (audioBtn && audioEl && audioIcon) {
		audioEl.addEventListener('timeupdate', updateCue);
		audioEl.addEventListener('seeked', updateCue);
		audioEl.addEventListener('pause', function () {
			if (audioEl.currentTime === 0) renderCue(-1);
		});
		audioEl.addEventListener('ended', function () {
			renderCue(-1);
			audioEl.currentTime = 0;
			resetBtn();
		});

		audioBtn.addEventListener('click', function () {
			if (audioEl.paused) {
				if (audioEl.ended) audioEl.currentTime = 0;
				var p = audioEl.play();
				if (p) {
					p.then(function () {
						audioIcon.innerHTML = PAUSE_SVG;
						audioBtn.setAttribute('aria-pressed', 'true');
						audioBtn.setAttribute('aria-label', 'Pause audio');
						updateCue();
					}).catch(function (err) {
						console.error('Audio play failed', err);
					});
				}
			} else {
				audioEl.pause();
				resetBtn();
			}
		});
	}

	// --- info panel ---------------------------------------------------------

	var infoBtn = document.getElementById('info-btn');
	var panel = document.getElementById('info-panel');
	if (infoBtn && panel) {
		infoBtn.addEventListener('click', function (e) {
			e.stopPropagation();
			var willOpen = panel.classList.contains('hidden');
			panel.classList.toggle('hidden', !willOpen);
			infoBtn.setAttribute('aria-expanded', String(willOpen));
		});
		document.addEventListener('click', function (e) {
			if (panel.classList.contains('hidden')) return;
			var target = e.target;
			if (panel.contains(target) || infoBtn.contains(target)) return;
			panel.classList.add('hidden');
			infoBtn.setAttribute('aria-expanded', 'false');
		});
	}
})();
