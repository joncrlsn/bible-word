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
		#print-summary { font-size: 0.9em; color: #94a3b8; margin-bottom: 1em; }
		@media print {
			body.has-result #site-header, body.has-result #form-card, body.has-result #loading,
			body.has-result #error-message, body.has-result #prompt-section,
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
			<p class="text-slate-400 text-sm">Research any word in any Bible verse — English, Hebrew, or Greek.</p>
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
					</div>
					<div>
						<label for="ref" class="block text-sm font-medium text-slate-300 mb-1">Reference</label>
						<input type="text" id="ref" name="ref" required placeholder='e.g. Colossians 1:13'
							   class="w-full px-4 py-2 bg-slate-950 border border-slate-700 rounded-lg focus:outline-none focus:ring-2 focus:ring-emerald-600 text-slate-100">
					</div>
					<div>
						<label for="word" class="block text-sm font-medium text-slate-300 mb-1">Word</label>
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
				<details class="border-t border-slate-700 pt-3">
					<summary class="text-sm font-medium text-slate-400 cursor-pointer hover:text-slate-200 select-none">About these prompts</summary>
					<div class="mt-2 text-sm text-slate-400 leading-relaxed">
						<p class="mb-2">Each prompt asks an AI researcher a series of questions about your word: its grammar and morphology, dictionary definitions, etymology, pronunciation, and what it means in context.</p>
						<p>The Hebrew and Greek prompts cite standard reference works — lexicons like <strong class="text-slate-300">BDAG</strong> (Bauer-Danker-Arndt-Gingrich), <strong class="text-slate-300">LEH</strong> (Lust-Eynik-Häuspi-Eber's Septuagint lexicon), <strong class="text-slate-300">HALOT</strong> (Hebrew and Aramaic Lexicon of the Old Testament), <strong class="text-slate-300">BDB</strong> (Brown-Driver-Briggs), <strong class="text-slate-300">Strong's Exhaustive Concordance</strong>, and <strong class="text-slate-300">Thayer's</strong> — along with historical dictionaries like Johnson's 1755, Webster's 1828, the Oxford English Dictionary (OED), and Black's Law Dictionary.</p>
					</div>
				</details>
				<div class="flex gap-3">
					<button type="submit" id="submit-btn"
							class="flex-1 px-6 py-3 bg-emerald-600 text-white rounded-lg hover:bg-emerald-700 transition touch-manipulation active:scale-95 disabled:opacity-50 disabled:cursor-not-allowed">
						Ask Parallel
					</button>
					<button type="button" id="google-btn"
							class="flex-1 px-6 py-3 bg-slate-700 text-white rounded-lg hover:bg-slate-600 transition touch-manipulation active:scale-95 disabled:opacity-50 disabled:cursor-not-allowed">
						Ask Google
					</button>
				</div>
			</form>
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

		function showError(msg) {
			errorText.textContent = msg;
			errorBox.classList.remove('hidden');
		}

		function hideError() {
			errorBox.classList.add('hidden');
		}

		// Persist form fields in localStorage so they survive page refresh
		const FORM_KEY = 'bible-word-form';

		function saveForm() {
			localStorage.setItem(FORM_KEY, JSON.stringify({
				template: templateSelect.value,
				ref: document.getElementById('ref').value,
				word: document.getElementById('word').value,
				translation: document.getElementById('translation').value,
				effort: document.getElementById('effort').value,
				raw: document.getElementById('raw').checked
			}));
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

		form.addEventListener('submit', async (e) => {
			e.preventDefault();
			hideError();
			result.classList.add('hidden');
			loading.classList.remove('hidden');
			submitBtn.disabled = true;
			googleBtn.disabled = true;

			const payload = buildPayload();

			const promptLabel = templateSelect.options[templateSelect.selectedIndex].textContent;
			saveForm();
			document.getElementById('print-summary').textContent =
				'Word study of "' + payload.word + '" in ' + payload.ref + ' (' + payload.translation + ') — ' + promptLabel + ' prompt.';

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

				if (data.prompt) {
					// Put each dash-separated prompt item on its own line for display
					promptText.textContent = data.prompt.replace(/ - (?=[A-Z0-9])/g, '\n- ');
					promptSection.classList.remove('hidden');
				} else {
					promptSection.classList.add('hidden');
				}

				if (payload.raw) {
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
					if (data.citations && data.citations.length) {
						sourcesList.innerHTML = '';
						for (const c of data.citations) {
							const li = document.createElement('li');
							const a = document.createElement('a');
							a.href = c.url;
							a.target = '_blank';
							a.rel = 'noopener';
							a.className = 'text-emerald-400 hover:text-emerald-300 underline break-all';
							a.textContent = c.title || c.url;
							li.appendChild(a);
							sourcesList.appendChild(li);
						}
						sourcesSection.classList.remove('hidden');
					} else {
						sourcesSection.classList.add('hidden');
					}
				}
				result.classList.remove('hidden');
				document.body.classList.add('has-result');
			} catch (err) {
				showError(err.message);
			} finally {
				loading.classList.add('hidden');
				submitBtn.disabled = false;
				googleBtn.disabled = false;
			}
		});

		// "Ask Google" builds the same prompt (minus the Parallel formatting
		// instruction) and opens it as a Google search in a new tab.
		googleBtn.addEventListener('click', async () => {
			hideError();
			// Open the tab synchronously so popup blockers allow it, then
			// navigate it once the prompt is built.
			const win = window.open('about:blank', '_blank');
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
				googleBtn.disabled = false;
			}
		});

		// Show debug-only options (reasoning effort, raw response) with ?debug in the URL
		if (new URLSearchParams(location.search).has('debug')) {
			document.getElementById('effort-field').classList.remove('hidden');
			document.getElementById('raw-field').classList.remove('hidden');
			document.getElementById('raw-field').classList.add('flex');
		}

		loadTemplates().then(restoreForm);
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
