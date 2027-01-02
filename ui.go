package main

import (
	"html/template"
	"net/http"
)

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>Bible Word Study</title>
	<script src="https://cdn.tailwindcss.com"></script>
	<style>
		#answer-text p { margin: 0.75em 0; }
		#answer-text p:first-child { margin-top: 0; }
		#answer-text p:last-child { margin-bottom: 0; }
		#answer-text ul { list-style: disc; padding-left: 1.5em; margin: 1em 0; }
		#answer-text ol { list-style: decimal; padding-left: 1.5em; margin: 1em 0; }
		#answer-text li { margin: 0.6em 0; }
		#answer-text li > p { margin: 0.4em 0; }
		#answer-text strong, #answer-text b { color: #f8fafc; font-weight: 600; }
		#answer-text a { color: #34d399; text-decoration: underline; }
		#answer-text a:hover { color: #6ee7b7; }
		#answer-text code { background: #0f172a; border: 1px solid #334155; border-radius: 0.25em; padding: 0.1em 0.35em; font-size: 0.875em; }
		#answer-text pre { background: #0f172a; border: 1px solid #334155; border-radius: 0.5em; padding: 0.75em 1em; overflow-x: auto; margin: 0.75em 0; }
		#answer-text pre code { background: none; border: none; padding: 0; }
		#answer-text blockquote { border-left: 3px solid #334155; padding-left: 1em; color: #94a3b8; margin: 0.75em 0; }
		#answer-text h1, #answer-text h2, #answer-text h3, #answer-text h4 { font-weight: 600; color: #f8fafc; margin: 1em 0 0.5em; }
		#answer-text h1 { font-size: 1.5em; }
		#answer-text h2 { font-size: 1.25em; }
		#answer-text h3 { font-size: 1.1em; }
		#answer-text hr { border-color: #334155; margin: 1em 0; }
		#ref-suggestions li { -webkit-tap-highlight-color: transparent; user-select: none; touch-action: manipulation; }
		#print-summary { font-size: 0.9em; color: #94a3b8; margin-bottom: 1em; }
		@media print {
			body.has-result #site-header, body.has-result #form-card, body.has-result #history-card,
			body.has-result #loading, body.has-result #error-message, body.has-result #prompt-section,
			body.has-result #raw-section, body.has-result #sources-section { display: none !important; }
			#print-summary { font-weight: 600; color: #000; }
			body { background: #fff; color: #000; }
			#answer-text, #answer-text p, #answer-text li { color: #000; }
			#answer-text a { color: #000; }
		}
	</style>
</head>
<body class="min-h-screen bg-slate-950 text-slate-50">
	<div class="container mx-auto px-4 py-8 max-w-4xl">
		<!-- Header -->
		<div id="site-header" class="mb-6 flex items-baseline gap-x-3 gap-y-1 flex-wrap">
			<h1 class="text-2xl font-bold">Bible Word Study</h1>
			<p class="text-slate-400 text-sm">Any word in any Bible verse — English, Hebrew, or Greek.</p>
		</div>

		<!-- Form -->
		<div id="form-card" class="bg-slate-900 rounded-lg shadow-lg p-6 mb-6 border border-slate-700">
			<form id="ask-form" class="space-y-4">
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<label for="template" class="block text-sm font-medium text-slate-300 mb-1">Prompt Template</label>
						<select id="template" name="template" required
								class="w-full px-4 py-2 bg-slate-950 border border-slate-700 rounded-lg focus:outline-none focus:ring-2 focus:ring-emerald-600 text-slate-100">
						</select>
					</div>
					<div>
						<label for="translation" class="block text-sm font-medium text-slate-300 mb-1">English Translation</label>
						<input type="text" id="translation" name="translation" value="KJV" placeholder="KJV"
							   class="w-full px-4 py-2 bg-slate-950 border border-slate-700 rounded-lg focus:outline-none focus:ring-2 focus:ring-emerald-600 text-slate-100">
						<p class="mt-1 text-xs text-slate-500">Verse preview supports KJV, WEB, ASV, Darby, BBE, BSB, Douay-Rheims, and OEB — other translations preview as KJV.</p>
					</div>
					<div class="relative">
						<label for="ref" class="block text-sm font-medium text-slate-300 mb-1">Reference</label>
						<input type="text" id="ref" name="ref" required placeholder='e.g. Colossians 1:13' autocomplete="off"
							   class="w-full px-4 py-2 bg-slate-950 border border-slate-700 rounded-lg focus:outline-none focus:ring-2 focus:ring-emerald-600 text-slate-100">
						<ul id="ref-suggestions" class="hidden absolute left-0 right-0 top-full mt-1 z-20 bg-slate-800 border border-slate-600 rounded-lg shadow-xl max-h-60 overflow-y-auto"></ul>
					</div>
					<div>
						<label for="word" class="block text-sm font-medium text-slate-300 mb-1">English Word</label>
						<input type="text" id="word" name="word" required placeholder='e.g. delivered'
							   class="w-full px-4 py-2 bg-slate-950 border border-slate-700 rounded-lg focus:outline-none focus:ring-2 focus:ring-emerald-600 text-slate-100">
					</div>
					<div id="effort-field" class="hidden">
						<label for="effort" class="block text-sm font-medium text-slate-300 mb-1">Reasoning effort</label>
						<select id="effort" name="effort"
								class="w-full px-4 py-2 bg-slate-950 border border-slate-700 rounded-lg focus:outline-none focus:ring-2 focus:ring-emerald-600 text-slate-100">
							<option value="low" selected>low (~$0.01)</option>
							<option value="medium">medium (~$0.05)</option>
							<option value="high">high (~$0.25)</option>
						</select>
					</div>
					<div id="raw-field" class="hidden items-end pb-1">
						<label class="flex items-center gap-2 text-sm text-slate-300 cursor-pointer">
							<input type="checkbox" id="raw" name="raw" class="rounded border-slate-600 bg-slate-950 text-emerald-600 focus:ring-emerald-600">
							Raw JSON response
						</label>
					</div>
				</div>
				<div id="verse-preview" class="hidden bg-slate-950 border border-slate-700 rounded-lg p-3">
					<div id="verse-preview-caption" class="text-xs text-slate-500 mb-1"></div>
					<div id="verse-preview-body" class="text-sm text-slate-300 leading-relaxed max-h-48 overflow-y-auto"></div>
				</div>
				<details class="border-t border-slate-700 pt-3">
					<summary class="text-sm font-medium text-slate-400 cursor-pointer hover:text-slate-200 select-none">About these prompts</summary>
					<div class="mt-2 text-sm text-slate-400 leading-relaxed">
						<p class="mb-2">Each prompt asks an AI researcher a series of questions about your word: its grammar and morphology, dictionary definitions, etymology, pronunciation, and what it means in context.</p>
						<p>The Hebrew and Greek prompts cite standard reference works — lexicons like <strong class="text-slate-300">BDAG</strong> (Bauer-Danker-Arndt-Gingrich), <strong class="text-slate-300">LEH</strong> (Lust-Eynik-Häuspi-Eber's Septuagint lexicon), <strong class="text-slate-300">HALOT</strong> (Hebrew and Aramaic Lexicon of the Old Testament), <strong class="text-slate-300">BDB</strong> (Brown-Driver-Briggs), <strong class="text-slate-300">Strong's Exhaustive Concordance</strong>, and <strong class="text-slate-300">Thayer's</strong> — along with historical dictionaries like Johnson's 1755, Webster's 1828, the Oxford English Dictionary (OED), and Black's Law Dictionary.</p>
					</div>
				</details>
				<div class="flex gap-3">
					<button type="submit" id="google-btn"
							class="flex-1 px-6 py-3 bg-emerald-600 text-white rounded-lg hover:bg-emerald-700 transition touch-manipulation active:scale-95 disabled:opacity-50 disabled:cursor-not-allowed">
						Ask Google AI
					</button>
					<button type="submit" id="submit-btn"
							class="flex-1 px-6 py-3 bg-slate-700 text-white rounded-lg hover:bg-slate-600 transition touch-manipulation active:scale-95 disabled:opacity-50 disabled:cursor-not-allowed">
						Ask Parallel AI
					</button>
				</div>
				<div class="flex justify-start">
					<button type="button" id="clear-fields"
							class="px-2 py-1 text-xs font-medium text-slate-500 hover:text-slate-300 transition">
						Clear fields
					</button>
				</div>
			</form>
		</div>

		<!-- Parallel AI History -->
		<div id="history-card" class="bg-slate-900 rounded-lg shadow-lg p-6 mb-6 border border-slate-700">
			<details id="history-details">
				<summary class="flex items-center justify-between cursor-pointer text-sm font-medium text-slate-300 hover:text-slate-100 select-none">
					<span>Parallel AI History <span id="history-count" class="ml-1 text-xs text-slate-500"></span></span>
					<span class="text-slate-500">&#9662;</span>
				</summary>
				<div class="mt-4 border-t border-slate-700 pt-4">
					<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
						<p class="text-xs text-slate-500">Saved in this browser only — no account or server storage.</p>
						<button type="button" id="history-clear"
								class="px-3 py-1.5 text-xs font-medium text-slate-300 bg-slate-800 border border-slate-600 rounded-lg hover:bg-slate-700 transition disabled:opacity-50 disabled:cursor-not-allowed">
							Clear history
						</button>
					</div>
					<p id="history-unavailable" class="hidden mt-3 text-xs text-amber-300">Browser storage is unavailable, so Parallel AI history cannot be saved or shown.</p>
					<p id="history-empty" class="mt-3 text-sm text-slate-500">No Parallel AI history yet.</p>
					<ul id="history-list" class="mt-3 space-y-2"></ul>
				</div>
			</details>
		</div>

		<!-- Loading State -->
		<div id="loading" class="hidden text-center py-12">
			<div class="animate-spin rounded-full h-12 w-12 border-b-2 border-emerald-600 mx-auto"></div>
			<p class="mt-4 text-slate-400">Researching (this can take 15-60s)...</p>
		</div>

		<!-- Error Message -->
		<div id="error-message" class="bg-red-950/60 border border-red-500/60 text-red-200 px-4 py-3 rounded-lg mb-6 hidden">
			<span id="error-text"></span>
		</div>

		<!-- Result -->
		<div id="result" class="hidden">
			<div class="bg-slate-900 rounded-lg shadow-lg p-6 border border-slate-700">
				<div id="result-badge" class="hidden mb-3 inline-block rounded border border-sky-500/40 bg-sky-950/60 px-3 py-1 text-xs font-medium text-sky-200"></div>
				<!-- Print-only summary of the query -->
				<div id="print-summary"></div>
				<details id="prompt-section" class="mb-4 hidden">
					<summary class="text-sm font-medium text-slate-400 cursor-pointer hover:text-slate-200">Prompt sent to AI</summary>
					<pre id="prompt-text" class="mt-2 bg-slate-950 border border-slate-700 rounded-lg p-4 text-xs text-slate-300 overflow-x-auto whitespace-pre-wrap"></pre>
				</details>
				<div id="answer-text" class="text-slate-200 leading-relaxed"></div>
				<div id="sources-section" class="mt-6 hidden">
					<h3 class="text-lg font-semibold mb-2">Sources</h3>
					<ul id="sources-list" class="space-y-2"></ul>
				</div>
				<div id="raw-section" class="mt-6 hidden">
					<h3 class="text-lg font-semibold mb-2">Raw Response</h3>
					<pre id="raw-json" class="bg-slate-950 border border-slate-700 rounded-lg p-4 text-xs text-slate-300 overflow-x-auto whitespace-pre-wrap"></pre>
				</div>
			</div>
		</div>
	</div>

	<script>
		const form = document.getElementById('ask-form');
		const submitBtn = document.getElementById('submit-btn');
		const loading = document.getElementById('loading');
		const errorBox = document.getElementById('error-message');
		const errorText = document.getElementById('error-text');
		const result = document.getElementById('result');
		const answerText = document.getElementById('answer-text');
		const sourcesSection = document.getElementById('sources-section');
		const sourcesList = document.getElementById('sources-list');
		const rawSection = document.getElementById('raw-section');
		const rawJson = document.getElementById('raw-json');
		const promptSection = document.getElementById('prompt-section');
		const promptText = document.getElementById('prompt-text');
		const templateSelect = document.getElementById('template');
		const googleBtn = document.getElementById('google-btn');
		const submitBtnHtml = submitBtn.innerHTML;
		const debugMode = new URLSearchParams(location.search).has('debug');
		const printSummary = document.getElementById('print-summary');
		const resultBadge = document.getElementById('result-badge');
		const historyCount = document.getElementById('history-count');
		const historyClearBtn = document.getElementById('history-clear');
		const historyEmpty = document.getElementById('history-empty');
		const historyList = document.getElementById('history-list');
		const historyUnavailable = document.getElementById('history-unavailable');

		function showError(msg) {
			errorText.textContent = msg;
			errorBox.classList.remove('hidden');
			hidePreview();
			errorBox.scrollIntoView({ behavior: 'smooth', block: 'center' });
		}

		function hideError() {
			errorBox.classList.add('hidden');
		}

		// Persist form fields in localStorage so they survive page refresh
		const FORM_KEY = 'bible-word-form';

		function saveForm() {
			try {
				localStorage.setItem(FORM_KEY, JSON.stringify({
					template: templateSelect.value,
					ref: document.getElementById('ref').value,
					word: document.getElementById('word').value,
					translation: document.getElementById('translation').value,
					effort: document.getElementById('effort').value,
					raw: document.getElementById('raw').checked
				}));
			} catch (e) { }
		}

		function restoreForm() {
			let saved;
			try { saved = JSON.parse(localStorage.getItem(FORM_KEY)); } catch (e) { return; }
			if (!saved) return;
			if (saved.template && [...templateSelect.options].some(o => o.value === saved.template)) {
				templateSelect.value = saved.template;
			}
			if (saved.ref) document.getElementById('ref').value = saved.ref;
			if (saved.word) document.getElementById('word').value = saved.word;
			if (saved.translation) document.getElementById('translation').value = saved.translation;
			if (saved.effort) document.getElementById('effort').value = saved.effort;
			if (saved.raw) document.getElementById('raw').checked = true;
		}

		function clearFields() {
			hideError();
			document.getElementById('ref').value = '';
			document.getElementById('word').value = '';
			document.getElementById('translation').value = 'KJV';
			hideSuggestions();
			hidePreview();
			if ([...templateSelect.options].some(o => o.value === 'greek-nt')) {
				templateSelect.value = 'greek-nt';
				templateSelect.dispatchEvent(new Event('change'));
			}
			saveForm();
		}

		document.getElementById('clear-fields').addEventListener('click', clearFields);

		function renderSources(citations) {
			sourcesList.innerHTML = '';
			const usable = (Array.isArray(citations) ? citations : []).filter(c =>
				c && typeof c.url === 'string' && c.url);
			for (const c of usable) {
				const li = document.createElement('li');
				const a = document.createElement('a');
				a.href = c.url;
				a.target = '_blank';
				a.rel = 'noopener';
				a.className = 'text-emerald-400 hover:text-emerald-300 underline break-all';
				a.textContent = typeof c.title === 'string' && c.title ? c.title : c.url;
				li.appendChild(a);
				sourcesList.appendChild(li);
			}
			sourcesSection.classList.toggle('hidden', usable.length === 0);
		}

		function resultSummary(meta) {
			return 'Word study of "' + meta.word + '" in ' + meta.ref + ' (' + meta.translation + ') — ' + meta.templateLabel + '.';
		}

		function renderResult(data, meta, sourceNote) {
			if (debugMode && data.prompt) {
				promptText.textContent = data.prompt;
				promptSection.classList.remove('hidden');
			} else {
				promptSection.classList.add('hidden');
			}

			if (meta.raw) {
				answerText.textContent = '';
				sourcesSection.classList.add('hidden');
				rawJson.textContent = JSON.stringify(data.raw !== undefined ? data.raw : data, null, 2);
				rawSection.classList.remove('hidden');
			} else {
				if (data.answer_html) {
					answerText.innerHTML = data.answer_html;
				} else {
					answerText.textContent = data.answer || '';
				}
				rawSection.classList.add('hidden');
				renderSources(data.citations);
			}

			if (sourceNote) {
				resultBadge.textContent = sourceNote;
				resultBadge.classList.remove('hidden');
			} else {
				resultBadge.classList.add('hidden');
			}

			printSummary.textContent = resultSummary(meta);
			result.classList.remove('hidden');
			document.body.classList.add('has-result');
			result.scrollIntoView({ behavior: 'smooth', block: 'start' });
		}

		// ---------- Parallel AI history ----------

		const HISTORY_KEY = 'bible-word-parallel-history-v1';
		const HISTORY_LIMIT = 10;
		const MAX_CITATIONS = 100;
		let historyEntries = [];
		let historyStorageOk = null;

		function historyStorageAvailable() {
			if (historyStorageOk !== null) return historyStorageOk;
			try {
				const testKey = HISTORY_KEY + '-test';
				localStorage.setItem(testKey, '1');
				localStorage.removeItem(testKey);
				historyStorageOk = true;
			} catch (e) {
				historyStorageOk = false;
			}
			return historyStorageOk;
		}

		function isQuotaError(e) {
			return !!e && (e.name === 'QuotaExceededError' || e.name === 'NS_ERROR_DOM_QUOTA_REACHED' || e.code === 22 || e.code === 1014);
		}

		function cleanCitations(citations) {
			if (!Array.isArray(citations)) return [];
			return citations
				.filter(c => c && typeof c === 'object' && typeof c.url === 'string' && c.url)
				.map(c => ({
					title: typeof c.title === 'string' && c.title ? c.title : c.url,
					url: c.url
				}))
				.slice(0, MAX_CITATIONS);
		}

		function isHistoryEntry(e) {
			return !!e && typeof e === 'object' &&
				typeof e.id === 'string' && e.id !== '' &&
				typeof e.createdAt === 'string' &&
				typeof e.template === 'string' &&
				typeof e.ref === 'string' &&
				typeof e.word === 'string';
		}

		function normalizeHistoryEntry(e) {
			return {
				id: e.id,
				createdAt: e.createdAt,
				template: e.template,
				templateLabel: typeof e.templateLabel === 'string' && e.templateLabel ? e.templateLabel : e.template,
				ref: e.ref,
				word: e.word,
				translation: typeof e.translation === 'string' && e.translation ? e.translation : 'KJV',
				effort: e.effort === 'medium' || e.effort === 'high' ? e.effort : 'low',
				raw: !!e.raw,
				prompt: typeof e.prompt === 'string' ? e.prompt : '',
				answer: typeof e.answer === 'string' ? e.answer : '',
				answer_html: typeof e.answer_html === 'string' ? e.answer_html : '',
				citations: cleanCitations(e.citations),
				raw_response: e.raw ? (e.raw_response === undefined ? null : e.raw_response) : null
			};
		}

		function loadHistoryEntries() {
			if (!historyStorageAvailable()) return [];
			try {
				const raw = localStorage.getItem(HISTORY_KEY);
				if (!raw) return [];
				const data = JSON.parse(raw);
				const list = Array.isArray(data) ? data : (data && Array.isArray(data.entries) ? data.entries : []);
				return list.filter(isHistoryEntry).slice(0, HISTORY_LIMIT).map(normalizeHistoryEntry);
			} catch (e) {
				return [];
			}
		}

		function persistHistory(entries) {
			if (!historyStorageAvailable()) return false;
			const trimmed = entries.slice(0, HISTORY_LIMIT);
			const write = list => localStorage.setItem(HISTORY_KEY, JSON.stringify({ version: 1, entries: list }));
			try {
				write(trimmed);
				historyEntries = trimmed;
				return true;
			} catch (e) {
				if (!isQuotaError(e)) return false;
			}
			for (let n = trimmed.length - 1; n >= 0; n--) {
				const candidate = trimmed.slice(0, n);
				try {
					write(candidate);
					historyEntries = candidate;
					return true;
				} catch (e2) {
					if (!isQuotaError(e2)) return false;
				}
			}
			try { localStorage.removeItem(HISTORY_KEY); } catch (e3) { }
			historyEntries = [];
			return false;
		}

		function historyTitle(entry) {
			return entry.templateLabel + ' — ' + entry.ref + ' — ' + entry.word + ' (' + entry.translation + ')';
		}

		function historyDate(entry) {
			const d = new Date(entry.createdAt);
			return isNaN(d.getTime()) ? entry.createdAt : d.toLocaleString();
		}

		function renderHistory() {
			const available = historyStorageAvailable();
			const count = historyEntries.length;
			historyCount.textContent = count ? '(' + count + ')' : '';
			historyClearBtn.disabled = !available || count === 0;
			historyUnavailable.classList.toggle('hidden', available);
			historyEmpty.classList.toggle('hidden', !available || count > 0);
			historyList.textContent = '';
			for (const entry of historyEntries) {
				const li = document.createElement('li');
				li.className = 'rounded-lg border border-slate-700 bg-slate-950 p-3';

				const top = document.createElement('div');
				top.className = 'flex items-start justify-between gap-3';
				const openBtn = document.createElement('button');
				openBtn.type = 'button';
				openBtn.className = 'history-open flex-1 min-w-0 text-left';
				openBtn.dataset.id = entry.id;
				const title = document.createElement('span');
				title.className = 'block text-sm font-medium text-slate-100 break-words';
				title.textContent = historyTitle(entry);
				const saved = document.createElement('span');
				saved.className = 'block text-xs text-slate-500 mt-1';
				saved.textContent = 'Saved ' + historyDate(entry);
				openBtn.appendChild(title);
				openBtn.appendChild(saved);
				const deleteBtn = document.createElement('button');
				deleteBtn.type = 'button';
				deleteBtn.className = 'history-delete shrink-0 px-2 py-1 text-xs font-medium text-slate-400 hover:text-red-300 border border-slate-700 rounded transition';
				deleteBtn.dataset.id = entry.id;
				deleteBtn.textContent = 'Delete';
				deleteBtn.setAttribute('aria-label', 'Delete ' + historyTitle(entry));
				top.appendChild(openBtn);
				top.appendChild(deleteBtn);

				const formBtn = document.createElement('button');
				formBtn.type = 'button';
				formBtn.className = 'history-form mt-2 px-2 py-1 text-xs font-medium text-slate-400 hover:text-slate-200 border border-slate-700 rounded transition';
				formBtn.dataset.id = entry.id;
				formBtn.textContent = 'Load in form';

				li.appendChild(top);
				li.appendChild(formBtn);
				historyList.appendChild(li);
			}
		}

		function historyResponse(entry) {
			if (entry.raw) {
				return {
					prompt: entry.prompt,
					raw: entry.raw_response !== null && entry.raw_response !== undefined ? entry.raw_response : {}
				};
			}
			return {
				prompt: entry.prompt,
				answer: entry.answer,
				answer_html: entry.answer_html,
				citations: entry.citations
			};
		}

		function addHistoryEntry(payload, data, promptLabel) {
			const entry = normalizeHistoryEntry({
				id: Date.now().toString(36) + '-' + Math.random().toString(36).slice(2, 8),
				createdAt: new Date().toISOString(),
				template: payload.template,
				templateLabel: promptLabel,
				ref: payload.ref,
				word: payload.word,
				translation: payload.translation,
				effort: payload.effort,
				raw: payload.raw,
				prompt: data.prompt || '',
				answer: data.answer || '',
				answer_html: data.answer_html || '',
				citations: cleanCitations(data.citations),
				raw_response: payload.raw ? (data.raw !== undefined ? data.raw : data) : null
			});
			historyEntries = [entry].concat(historyEntries.filter(e => e.id !== entry.id)).slice(0, HISTORY_LIMIT);
			persistHistory(historyEntries);
			renderHistory();
		}

		function openHistoryEntry(id) {
			const entry = historyEntries.find(e => e.id === id);
			if (!entry) return;
			hideError();
			renderResult(historyResponse(entry), entry, 'From Parallel AI history · saved ' + historyDate(entry));
		}

		function loadHistoryForm(entry) {
			hideError();
			const templateOk = [...templateSelect.options].some(o => o.value === entry.template);
			if (templateOk) templateSelect.value = entry.template;
			document.getElementById('ref').value = entry.ref || '';
			document.getElementById('word').value = entry.word || '';
			document.getElementById('translation').value = entry.translation || 'KJV';
			document.getElementById('effort').value = entry.effort || 'low';
			document.getElementById('raw').checked = !!entry.raw;
			saveForm();
			updateSuggestions();
			schedulePreview(50);
			document.getElementById('form-card').scrollIntoView({ behavior: 'smooth', block: 'start' });
			if (!templateOk) {
				showError('The saved prompt template is no longer available; other fields were restored.');
			}
		}

		function deleteHistoryEntry(id) {
			historyEntries = historyEntries.filter(e => e.id !== id);
			persistHistory(historyEntries);
			renderHistory();
		}

		function clearHistory() {
			if (!historyEntries.length) return;
			if (!confirm('Clear all Parallel AI history from this browser?')) return;
			historyEntries = [];
			persistHistory(historyEntries);
			renderHistory();
		}

		historyClearBtn.addEventListener('click', clearHistory);
		historyList.addEventListener('click', (e) => {
			const openBtn = e.target.closest('.history-open');
			if (openBtn) {
				openHistoryEntry(openBtn.dataset.id);
				return;
			}
			const formBtn = e.target.closest('.history-form');
			if (formBtn) {
				const entry = historyEntries.find(x => x.id === formBtn.dataset.id);
				if (entry) loadHistoryForm(entry);
				return;
			}
			const deleteBtn = e.target.closest('.history-delete');
			if (deleteBtn) deleteHistoryEntry(deleteBtn.dataset.id);
		});

		async function loadTemplates() {
			try {
				const resp = await fetch('/api/v1/templates');
				const data = await resp.json();
				for (const t of data.templates || []) {
					const opt = document.createElement('option');
					opt.value = t.name;
					opt.textContent = t.label || t.name;
					templateSelect.appendChild(opt);
				}
			} catch (e) {
				showError('Failed to load templates: ' + e.message);
			}
		}

		function buildPayload() {
			return {
				template: document.getElementById('template').value,
				ref: document.getElementById('ref').value.trim(),
				word: document.getElementById('word').value.trim(),
				effort: document.getElementById('effort').value,
				translation: document.getElementById('translation').value.trim() || 'KJV',
				raw: document.getElementById('raw').checked
			};
		}

		// Clear stale validation errors as soon as the user edits the form
		form.addEventListener('input', hideError);
		form.addEventListener('change', hideError);

		form.addEventListener('submit', async (e) => {
			e.preventDefault();
			// Ask Google is the first submit button, so it is also the
			// implicit target when Enter is pressed in a field.
			if (e.submitter === googleBtn) {
				await askGoogle();
				return;
			}
			hideError();
			result.classList.add('hidden');
			loading.classList.remove('hidden');
			loading.scrollIntoView({ behavior: 'smooth', block: 'center' });
			submitBtn.disabled = true;
			googleBtn.disabled = true;
			submitBtn.innerHTML = '<span class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent align-middle mr-2"></span>Researching…';

			const payload = buildPayload();

			const promptLabel = templateSelect.options[templateSelect.selectedIndex].textContent;
			saveForm();

			try {
				const resp = await fetch('/api/v1/ask', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify(payload)
				});
				const text = await resp.text();

				if (!resp.ok) {
					throw new Error(text || ('HTTP ' + resp.status));
				}

				const data = JSON.parse(text);

				try {
					addHistoryEntry(payload, data, promptLabel);
				} catch (historyErr) {
					// History is best-effort and must not break a successful search.
				}
				renderResult(data, {
					templateLabel: promptLabel,
					ref: payload.ref,
					word: payload.word,
					translation: payload.translation,
					raw: payload.raw
				}, '');
			} catch (err) {
				showError(err.message);
			} finally {
				loading.classList.add('hidden');
				submitBtn.disabled = false;
				googleBtn.disabled = false;
				submitBtn.innerHTML = submitBtnHtml;
			}
		});

		// "Ask Google" builds the same prompt (minus the Parallel formatting
		// instruction) and opens it as a Google search in a new tab.
		async function askGoogle() {
			hideError();
			// Open the tab synchronously so popup blockers allow it, then
			// navigate it once the prompt is built.
			const win = window.open('about:blank', '_blank');
			submitBtn.disabled = true;
			googleBtn.disabled = true;
			try {
				const resp = await fetch('/api/v1/prompt', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify(buildPayload())
				});
				const text = await resp.text();
				if (!resp.ok) {
					throw new Error(text || ('HTTP ' + resp.status));
				}
				const data = JSON.parse(text);
				// udm=50 selects Google's AI Mode results
				const url = 'https://www.google.com/search?udm=50&q=' + encodeURIComponent(data.prompt || '');
				if (win) {
					win.location.href = url;
				} else {
					window.open(url, '_blank');
				}
			} catch (err) {
				if (win) win.close();
				showError(err.message);
			} finally {
				submitBtn.disabled = false;
				googleBtn.disabled = false;
			}
		}

		// ---------- Reference autocomplete + verse preview ----------
		const refInput = document.getElementById('ref');
		const translationInput = document.getElementById('translation');
		const sugBox = document.getElementById('ref-suggestions');
		const previewEl = document.getElementById('verse-preview');
		const previewCaption = document.getElementById('verse-preview-caption');
		const previewBody = document.getElementById('verse-preview-body');
		const BIBLE_API = 'https://bible-api.com';
		const MAX_PREVIEW_VERSES = 300;

		let bibleBooks = [];
		let bookMatchers = [];
		let suggestSuppressed = false;
		let sugItems = [];
		let sugActive = -1;
		const chapterCache = new Map();
		let previewTimer = null;
		let previewSeq = 0;

		async function loadBible() {
			try {
				const resp = await fetch('/api/v1/bible-structure');
				if (!resp.ok) return;
				bibleBooks = await resp.json();
				bookMatchers = [];
				for (const b of bibleBooks) {
					const keys = [b.name, b.abbrev, ...(b.aliases || [])]
						.map(s => s.toLowerCase()).filter(Boolean);
					bookMatchers.push({ book: b, keys });
				}
				bookMatchers.sort((a, b) =>
					Math.max(...b.keys.map(k => k.length)) - Math.max(...a.keys.map(k => k.length)));
			} catch (e) { /* autocomplete/preview unavailable */ }
		}

		// Longest book-name/alias prefix match; returns {book, rest} or null.
		function matchBook(q) {
			for (const m of bookMatchers) {
				for (const k of m.keys) {
					if (q === k) return { book: m.book, rest: '' };
					if (q.startsWith(k)) {
						const rest = q.slice(k.length);
						const c = rest.charAt(0);
						if (c === ' ' || (c >= '0' && c <= '9')) {
							return { book: m.book, rest: rest.trim() };
						}
					}
				}
			}
			return null;
		}

		// Maps the selected prompt template to the testament it covers:
		// "-ot"/"-nt" suffixes restrict; anything else (english) allows all.
		function templateTestament() {
			const t = templateSelect.value;
			if (t.endsWith('-ot')) return 'ot';
			if (t.endsWith('-nt')) return 'nt';
			return 'all';
		}

		function bookAllowed(book) {
			const want = templateTestament();
			return want === 'all' || book.testament === want;
		}

		// Splits books matching q into those allowed by the selected template
		// and those filtered out by testament.
		function bookMatches(q) {
			const allowed = [], blocked = [];
			for (const b of bibleBooks) {
				const keys = [b.name, b.abbrev, ...(b.aliases || [])].map(s => s.toLowerCase());
				const hit = keys.some(k =>
					k.startsWith(q) || (/^\d+ /.test(k) && k.slice(k.indexOf(' ') + 1).startsWith(q)));
				if (hit) (bookAllowed(b) ? allowed : blocked).push(b);
			}
			return { allowed: allowed, blocked: blocked };
		}

		// Non-selectable dropdown notice explaining why books were filtered out.
		function testamentNotice(blocked) {
			const want = templateTestament();
			if (want === 'all' || !blocked.length) return null;
			const which = blocked[0].testament === 'ot' ? 'Old Testament' : 'New Testament';
			const wantWhich = want === 'ot' ? 'Old Testament' : 'New Testament';
			const label = templateSelect.options[templateSelect.selectedIndex].textContent;
			const names = blocked.slice(0, 2).map(b => '"' + b.name + '"').join(', ') +
				(blocked.length > 2 ? ' and ' + (blocked.length - 2) + ' more' : '');
			const verb = blocked.length === 1 ? 'is an' : 'are';
			return {
				notice: true,
				label: names + ' ' + verb + ' ' + which + ' book' + (blocked.length > 1 ? 's' : '') +
					' — the ' + label + ' prompt covers ' + wantWhich + ' books only',
				value: ''
			};
		}

		function computeSuggestions() {
			const q = refInput.value.trim().toLowerCase();
			if (!q || !bibleBooks.length) return [];
			const m = matchBook(q);
			if (!m) {
				const matches = bookMatches(q);
				const items = matches.allowed.slice(0, 8)
					.map(b => ({ label: b.name, value: b.name + ' ' }));
				const notice = testamentNotice(matches.blocked);
				if (notice) items.push(notice);
				return items;
			}
			const book = m.book;
			if (!bookAllowed(book)) {
				const notice = testamentNotice([book]);
				return notice ? [notice] : [];
			}
			const rest = m.rest;
			if (rest === '') {
				// Exact alias/abbrev match (e.g. "joh", "jn"): offer the
				// canonical name so it can be completed to "John ".
				if (q !== book.name.toLowerCase()) {
					return [{ label: book.name, value: book.name + ' ' }];
				}
				return [];
			}
			const cm = rest.match(/^(\d{1,3})(?::(\d{0,3}))?/);
			if (!cm) return [];
			const firstNum = parseInt(cm[1], 10);
			const name = book.name;
			// Single-chapter books (Jude, Obadiah, Philemon, 2-3 John):
			// "Jude 5" means verse 5, matching bible-api.com.
			if (cm[2] === undefined && book.chapters.length === 1) {
				const out = [];
				const max = book.chapters[0];
				for (let v = 1; v <= max && out.length < 10; v++) {
					if (String(v).startsWith(cm[1])) {
						const r = name + ' ' + v;
						out.push({ label: r, value: r });
					}
				}
				return out;
			}
			const ch = firstNum;
			if (ch < 1 || ch > book.chapters.length) return [];
			if (rest.slice(cm[0].length) !== '') return []; // range/list being typed
			if (cm[2] !== undefined) {
				// Verse prefix (possibly empty for "John 3:")
				const max = book.chapters[ch - 1];
				const out = [];
				for (let v = 1; v <= max && out.length < 10; v++) {
					if (String(v).startsWith(cm[2])) {
						const r = name + ' ' + ch + ':' + v;
						out.push({ label: r, value: r });
					}
				}
				return out;
			}
			// Chapter prefix
			const out = [];
			for (let c = 1; c <= book.chapters.length && out.length < 10; c++) {
				if (String(c).startsWith(cm[1])) {
					out.push({ label: name + ' ' + c, value: name + ' ' + c });
				}
			}
			return out;
		}

		function suggestionClass(s, i) {
			if (s.notice) return 'px-3 py-2 text-sm text-slate-500 italic cursor-default';
			return 'px-3 py-2 text-sm cursor-pointer ' +
				(i === sugActive ? 'bg-slate-700 text-white' : 'text-slate-200');
		}

		function renderSuggestions() {
			sugBox.textContent = '';
			sugItems.forEach((s, i) => {
				const li = document.createElement('li');
				li.className = suggestionClass(s, i);
				li.textContent = s.label;
				if (!s.notice) {
					// iOS Safari can still move focus on tap even when
					// pointerdown is prevented, so cover touchstart and
					// click too. chooseSuggestion empties sugItems, making
					// repeat firings harmless no-ops.
					const pick = (e) => {
						e.preventDefault();
						chooseSuggestion(i);
					};
					li.addEventListener('pointerdown', pick);
					li.addEventListener('touchstart', pick, { passive: false });
					li.addEventListener('click', pick);
					li.addEventListener('mouseenter', () => {
						sugActive = i;
						paintSuggestions();
					});
				}
				sugBox.appendChild(li);
			});
			sugBox.classList.toggle('hidden', sugItems.length === 0);
		}

		function paintSuggestions() {
			for (let i = 0; i < sugBox.children.length; i++) {
				sugBox.children[i].className = suggestionClass(sugItems[i], i);
			}
		}

		function updateSuggestions() {
			if (suggestSuppressed || document.activeElement !== refInput || !bibleBooks.length) {
				hideSuggestions();
				return;
			}
			sugItems = computeSuggestions();
			sugActive = -1;
			renderSuggestions();
		}

		function hideSuggestions() {
			sugItems = [];
			sugActive = -1;
			sugBox.classList.add('hidden');
		}

		function chooseSuggestion(i) {
			const s = sugItems[i];
			if (!s || s.notice) return;
			refInput.value = s.value;
			refInput.setSelectionRange(s.value.length, s.value.length);
			suggestSuppressed = true;
			hideSuggestions();
			refInput.focus();
			schedulePreview(50);
		}

		refInput.addEventListener('input', () => {
			suggestSuppressed = false;
			updateSuggestions();
			schedulePreview();
		});
		refInput.addEventListener('focus', updateSuggestions);
		refInput.addEventListener('blur', hideSuggestions);
		refInput.addEventListener('keydown', (e) => {
			if (sugBox.classList.contains('hidden')) return;
			if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
				e.preventDefault();
				if (!sugItems.length) return;
				const dir = e.key === 'ArrowDown' ? 1 : -1;
				const n = sugItems.length;
				for (let step = 0; step < n; step++) {
					sugActive = (sugActive + dir + n) % n;
					if (!sugItems[sugActive].notice) break;
				}
				paintSuggestions();
				const li = sugBox.children[sugActive];
				if (li) li.scrollIntoView({ block: 'nearest' });
			} else if (e.key === 'Enter' && sugActive >= 0 && !sugItems[sugActive].notice) {
				e.preventDefault();
				chooseSuggestion(sugActive);
			} else if (e.key === 'Escape') {
				hideSuggestions();
			} else if (e.key === 'Tab') {
				// Hide before the browser picks the next tab stop: a scrollable
				// dropdown is itself tabbable in Firefox, and hiding it during
				// blur would drop focus on the document body instead.
				hideSuggestions();
			}
		});
		translationInput.addEventListener('input', () => schedulePreview());
		templateSelect.addEventListener('change', () => {
			updateSuggestions();
			schedulePreview();
		});

		// ---------- Verse preview ----------

		// Maps common English-translation names to bible-api.com identifiers.
		// Unknown values fall back to KJV.
		const TRANSLATION_IDS = {
			kjv: 'kjv', kingjames: 'kjv', kingjamesversion: 'kjv',
			web: 'web', worldenglishbible: 'web', worldenglish: 'web',
			webbe: 'webbe', worldenglishbiblebritish: 'webbe',
			asv: 'asv', americanstandard: 'asv', americanstandardversion: 'asv',
			darby: 'darby', darbybible: 'darby',
			bbe: 'bbe', bibleinbasicenglish: 'bbe', basicenglish: 'bbe',
			bsb: 'bsb', bereanstandardbible: 'bsb', berean: 'bsb',
			dra: 'dra', douay: 'dra', douayrheims: 'dra',
			oeb: 'oeb-us', openenglishbible: 'oeb-us', oebus: 'oeb-us',
			oebcw: 'oeb-cw'
		};

		function translationId() {
			const raw = translationInput.value.trim().toLowerCase().replace(/[^a-z0-9]/g, '');
			return TRANSLATION_IDS[raw] || 'kjv';
		}

		// Parses a reference into {book, spans:[{ch,v1,v2}]} or null.
		// Supports "John 3", "John 3:16", "John 3:16-18", "John 3:16-4:2",
		// and comma verse lists like "Matthew 25:31-33,46".
		function parseRef(q) {
			const s = q.trim();
			if (!s || !bibleBooks.length) return null;
			const m = matchBook(s.toLowerCase());
			if (!m || m.rest === '') return null;
			const book = m.book;
			const maxFor = c => book.chapters[c - 1];
			const cm = m.rest.match(/^(\d{1,3})(?::(.*))?$/);
			if (!cm) return null;
			const firstNum = parseInt(cm[1], 10);
			const spans = [];
			let total = 0;
			const addSpan = (ch, v1, v2) => {
				const max = maxFor(ch);
				if (ch < 1 || ch > book.chapters.length || v1 < 1 || v2 < v1 || v2 > max) return false;
				spans.push({ ch: ch, v1: v1, v2: v2 });
				total += v2 - v1 + 1;
				return total <= MAX_PREVIEW_VERSES;
			};
			// Single-chapter books: "Jude 3" means verse 3 (bible-api.com agrees)
			if (cm[2] === undefined && book.chapters.length === 1) {
				if (!addSpan(1, firstNum, firstNum)) return null;
				return { book: book, spans: spans };
			}
			const firstCh = firstNum;
			if (firstCh < 1 || firstCh > book.chapters.length) return null;
			let truncated = false;
			if (cm[2] === undefined) {
				// Chapter-only ref: preview just the first two verses
				const max = maxFor(firstCh);
				truncated = max > 2;
				if (!addSpan(firstCh, 1, Math.min(2, max))) return null;
			} else {
				let curCh = firstCh;
				for (const itemRaw of cm[2].split(',')) {
					const item = itemRaw.trim();
					let im = item.match(/^(\d+)\s*[-–]\s*(?:(\d+)\s*:\s*)?(\d+)$/);
					if (im) {
						const v1 = parseInt(im[1], 10);
						const endCh = im[2] ? parseInt(im[2], 10) : curCh;
						const v2 = parseInt(im[3], 10);
						if (endCh === curCh) {
							if (!addSpan(curCh, v1, v2)) return null;
						} else if (endCh > curCh) {
							if (!addSpan(curCh, v1, maxFor(curCh))) return null;
							for (let c = curCh + 1; c < endCh; c++) {
								if (!addSpan(c, 1, maxFor(c))) return null;
							}
							if (!addSpan(endCh, 1, v2)) return null;
							curCh = endCh;
						} else {
							return null;
						}
					} else if ((im = item.match(/^(\d+)\s*:\s*(\d+)$/))) {
						curCh = parseInt(im[1], 10);
						if (!addSpan(curCh, parseInt(im[2], 10), parseInt(im[2], 10))) return null;
					} else if ((im = item.match(/^(\d+)$/))) {
						if (!addSpan(curCh, parseInt(im[1], 10), parseInt(im[1], 10))) return null;
					} else {
						return null;
					}
				}
			}
			return { book: book, spans: spans, truncated: truncated };
		}

		function fetchChapter(bookId, ch, tid) {
			const key = tid + '|' + bookId + '|' + ch;
			if (!chapterCache.has(key)) {
				const p = fetch(BIBLE_API + '/data/' + tid + '/' + bookId + '/' + ch)
					.then(resp => {
						if (!resp.ok) throw new Error('HTTP ' + resp.status);
						return resp.json();
					})
					.then(d => ({
						verses: d.verses || [],
						tname: (d.translation && d.translation.name) || ''
					}))
					.catch(e => {
						chapterCache.delete(key);
						throw e;
					});
				chapterCache.set(key, p);
			}
			return chapterCache.get(key);
		}

		function hidePreview() {
			previewEl.classList.add('hidden');
		}

		function schedulePreview(delay) {
			clearTimeout(previewTimer);
			previewTimer = setTimeout(runPreview, delay == null ? 600 : delay);
		}

		// Shows the preview box as a testament-mismatch warning instead of
		// verse text — used when the reference's book doesn't fit the
		// selected prompt template.
		function showTestamentWarning(book) {
			const want = templateTestament();
			const which = book.testament === 'ot' ? 'an Old Testament' : 'a New Testament';
			const wantWhich = want === 'ot' ? 'an Old Testament' : 'a New Testament';
			const label = templateSelect.options[templateSelect.selectedIndex].textContent;
			previewBody.textContent = '';
			previewCaption.textContent = '"' + book.name + '" is ' + which + ' book — ' +
				'the ' + label + ' prompt covers ' + wantWhich + ' books only';
			previewCaption.classList.add('text-amber-400');
			previewCaption.classList.remove('text-slate-500');
			previewEl.classList.remove('hidden');
		}

		async function runPreview() {
			const seq = ++previewSeq;
			const parsed = parseRef(refInput.value);
			if (!parsed) {
				hidePreview();
				return;
			}
			const want = templateTestament();
			if (want !== 'all' && parsed.book.testament !== want) {
				showTestamentWarning(parsed.book);
				return;
			}
			const tid = translationId();
			const chaptersNeeded = [...new Set(parsed.spans.map(s => s.ch))];
			try {
				const results = await Promise.all(
					chaptersNeeded.map(c => fetchChapter(parsed.book.id, c, tid)));
				if (seq !== previewSeq) return;
				renderPreview(parsed, results, chaptersNeeded);
			} catch (e) {
				if (seq === previewSeq) hidePreview();
			}
		}

		function renderPreview(parsed, results, chaptersNeeded) {
			const byCh = {};
			let tname = '';
			results.forEach((res, i) => {
				byCh[chaptersNeeded[i]] = res;
				if (!tname) tname = res.tname;
			});
			previewBody.textContent = '';
			let lastCh = 0;
			let count = 0;
			for (const s of parsed.spans) {
				const res = byCh[s.ch];
				if (!res) continue;
				if (s.ch !== lastCh) {
					lastCh = s.ch;
					if (count > 0) {
						const marker = document.createElement('div');
						marker.className = 'text-slate-500 italic mt-2 mb-1';
						marker.textContent = parsed.book.name + ' ' + s.ch;
						previewBody.appendChild(marker);
					}
				}
				const vmap = {};
				for (const v of res.verses) vmap[v.verse] = v.text;
				for (let v = s.v1; v <= s.v2; v++) {
					const text = vmap[v];
					if (text === undefined) continue;
					const row = document.createElement('div');
					row.className = 'flex gap-2';
					const sup = document.createElement('sup');
					sup.className = 'text-slate-500';
					sup.textContent = v;
					const span = document.createElement('span');
					span.textContent = String(text).replace(/\s+/g, ' ').trim();
					row.appendChild(sup);
					row.appendChild(span);
					previewBody.appendChild(row);
					count++;
				}
			}
			if (!count) {
				hidePreview();
				return;
			}
			let caption = (tname || 'Bible') + ' — ' + refInput.value.trim();
			if (parsed.truncated) caption += ' · first 2 verses shown';
			previewCaption.textContent = caption;
			previewCaption.classList.remove('text-amber-400');
			previewCaption.classList.add('text-slate-500');
			previewEl.classList.remove('hidden');
		}

		historyEntries = loadHistoryEntries();
		renderHistory();

		// Show debug-only options (reasoning effort, raw response, prompt) with ?debug in the URL
		if (debugMode) {
			document.getElementById('effort-field').classList.remove('hidden');
			document.getElementById('raw-field').classList.remove('hidden');
			document.getElementById('raw-field').classList.add('flex');
		}

		Promise.all([loadTemplates(), loadBible()]).then(() => {
			restoreForm();
			schedulePreview(100);
		});
	</script>
</body>
</html>`

// ServeUI serves the single-page web interface
func ServeUI(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.New("ui").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.Execute(w, nil)
}
