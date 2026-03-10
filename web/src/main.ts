import { PDFDocument } from "pdf-lib";
import "./styles.css";

type MergeItem = {
  id: string;
  file: File;
  pageCount: number;
  sizeLabel: string;
};

const app = document.querySelector<HTMLDivElement>("#app");

if (!app) {
  throw new Error("App root not found");
}

const state = {
  items: [] as MergeItem[],
  activeDragId: "" as string,
  resultUrl: "" as string,
  resultName: "" as string,
  resultInfo: "" as string,
  status: "Bereit für lokale Zusammenführung." as string,
  busy: false
};

app.innerHTML = `
  <main class="shell">
    <section class="hero-panel">
      <div class="hero-copy">
        <p class="eyebrow">pdfzus merge site</p>
        <h1>PDFs zusammenfügen, ohne dass Ihre Dateien den Browser verlassen.</h1>
        <p class="lede">
          Diese eigenständige Demo zeigt den Kern von <a href="https://pdfzus.de/" target="_blank" rel="noreferrer">pdfzus.de</a>:
          mehrere PDFs hochladen, Reihenfolge frei ziehen, lokal kombinieren und sofort herunterladen.
        </p>
        <div class="hero-notes">
          <div>
            <span>01</span>
            <strong>Lokal im Browser</strong>
            <p>Keine API, kein Fremdserver, keine versteckten Uploads.</p>
          </div>
          <div>
            <span>02</span>
            <strong>Reihenfolge per Drag & Drop</strong>
            <p>Ordnen Sie Bewerbungen, Reports oder Anhänge exakt vor dem Merge.</p>
          </div>
          <div>
            <span>03</span>
            <strong>Sauberer Download</strong>
            <p>Sie erhalten eine neue Datei und behalten Ihre Originale unverändert.</p>
          </div>
        </div>
      </div>
      <aside class="tool-panel">
        <div class="tool-topline">
          <span class="pill">Datenschutzfreundlich</span>
          <span class="tool-state" data-role="status">Bereit für lokale Zusammenführung.</span>
        </div>
        <label class="dropzone" for="pdf-input" data-role="dropzone">
          <input id="pdf-input" type="file" multiple accept="application/pdf" />
          <span class="drop-kicker">Dateien wählen oder hineinziehen</span>
          <strong>Mehrere PDFs hinzufügen</strong>
          <p>Mindestens zwei Dateien ergeben eine saubere Merge-Pipeline.</p>
        </label>

        <section class="queue-card">
          <div class="queue-head">
            <h2>Reihenfolge</h2>
            <button type="button" class="ghost-button" data-action="clear">Liste leeren</button>
          </div>
          <ol class="file-list" data-role="file-list"></ol>
        </section>

        <div class="actions">
          <button type="button" class="primary-button" data-action="merge">
            PDF jetzt zusammenfügen
          </button>
          <a class="download-button hidden" data-role="download" download>
            Zusammengeführte Datei laden
          </a>
        </div>
        <p class="result-note" data-role="result"></p>
      </aside>
    </section>

    <section class="trust-band">
      <p>Geeignet für Angebotsunterlagen, Bewerbungen, Monatsreports und jede Situation, in der Dokumente schnell zu einer Datei werden sollen.</p>
      <a href="https://pdfzus.de/" target="_blank" rel="noreferrer">Mehr Werkzeuge auf pdfzus.de ansehen</a>
    </section>
  </main>
`;

const input = app.querySelector<HTMLInputElement>("#pdf-input");
const statusNode = app.querySelector<HTMLElement>("[data-role='status']");
const fileList = app.querySelector<HTMLOListElement>("[data-role='file-list']");
const resultNode = app.querySelector<HTMLElement>("[data-role='result']");
const downloadLink = app.querySelector<HTMLAnchorElement>("[data-role='download']");
const mergeButton = app.querySelector<HTMLButtonElement>("[data-action='merge']");
const clearButton = app.querySelector<HTMLButtonElement>("[data-action='clear']");
const dropzone = app.querySelector<HTMLElement>("[data-role='dropzone']");

if (!input || !statusNode || !fileList || !resultNode || !downloadLink || !mergeButton || !clearButton || !dropzone) {
  throw new Error("App controls not found");
}

const formatBytes = (bytes: number) => {
  const units = ["B", "KB", "MB", "GB"];
  let value = bytes;
  let unit = units[0];

  for (let index = 1; index < units.length && value >= 1024; index += 1) {
    value /= 1024;
    unit = units[index];
  }

  return `${value.toFixed(value >= 10 || unit === "B" ? 0 : 1)} ${unit}`;
};

const resetResult = () => {
  if (state.resultUrl) {
    URL.revokeObjectURL(state.resultUrl);
  }

  state.resultUrl = "";
  state.resultName = "";
  state.resultInfo = "";
};

const setStatus = (message: string) => {
  state.status = message;
  statusNode.textContent = message;
};

const renderList = () => {
  fileList.innerHTML = "";

  if (state.items.length === 0) {
    const empty = document.createElement("li");
    empty.className = "empty-state";
    empty.textContent = "Noch keine PDFs ausgewählt.";
    fileList.append(empty);
  } else {
    state.items.forEach((item, index) => {
      const row = document.createElement("li");
      row.className = "file-row";
      row.draggable = true;
      row.dataset.id = item.id;
      row.innerHTML = `
        <div class="row-index">${String(index + 1).padStart(2, "0")}</div>
        <div class="row-copy">
          <strong>${item.file.name}</strong>
          <p>${item.pageCount} Seiten · ${item.sizeLabel}</p>
        </div>
        <div class="row-actions">
          <button type="button" class="mini-button" data-action="up">↑</button>
          <button type="button" class="mini-button" data-action="down">↓</button>
          <button type="button" class="mini-button danger" data-action="remove">Entfernen</button>
        </div>
      `;

      row.addEventListener("dragstart", () => {
        state.activeDragId = item.id;
        row.classList.add("dragging");
      });

      row.addEventListener("dragend", () => {
        state.activeDragId = "";
        row.classList.remove("dragging");
      });

      row.addEventListener("dragover", (event) => {
        event.preventDefault();
        row.classList.add("drag-over");
      });

      row.addEventListener("dragleave", () => {
        row.classList.remove("drag-over");
      });

      row.addEventListener("drop", (event) => {
        event.preventDefault();
        row.classList.remove("drag-over");

        const from = state.items.findIndex((entry) => entry.id === state.activeDragId);
        const to = state.items.findIndex((entry) => entry.id === item.id);

        if (from < 0 || to < 0 || from === to) {
          return;
        }

        const [moved] = state.items.splice(from, 1);
        state.items.splice(to, 0, moved);
        render();
      });

      row.addEventListener("click", (event) => {
        const target = event.target as HTMLElement;
        const action = target.dataset.action;

        if (!action) {
          return;
        }

        if (action === "remove") {
          state.items = state.items.filter((entry) => entry.id !== item.id);
        }

        if (action === "up" && index > 0) {
          const previous = state.items[index - 1];
          state.items[index - 1] = item;
          state.items[index] = previous;
        }

        if (action === "down" && index < state.items.length - 1) {
          const next = state.items[index + 1];
          state.items[index + 1] = item;
          state.items[index] = next;
        }

        render();
      });

      fileList.append(row);
    });
  }

  mergeButton.disabled = state.busy || state.items.length < 2;
  clearButton.disabled = state.busy || state.items.length === 0;
  downloadLink.classList.toggle("hidden", !state.resultUrl);
  resultNode.textContent = state.resultInfo;
};

const render = () => {
  downloadLink.href = state.resultUrl;
  downloadLink.download = state.resultName || "pdfzus-merge.pdf";
  renderList();
};

const appendFiles = async (files: File[]) => {
  const pdfFiles = files.filter((file) => file.type === "application/pdf" || file.name.toLowerCase().endsWith(".pdf"));

  if (pdfFiles.length === 0) {
    setStatus("Nur PDF-Dateien werden akzeptiert.");
    return;
  }

  setStatus("PDF-Dateien werden geprüft …");

  for (const file of pdfFiles) {
    const bytes = await file.arrayBuffer();
    const document = await PDFDocument.load(bytes, { ignoreEncryption: true });
    state.items.push({
      id: crypto.randomUUID(),
      file,
      pageCount: document.getPageCount(),
      sizeLabel: formatBytes(file.size)
    });
  }

  resetResult();
  setStatus(`${state.items.length} Datei(en) bereit.`);
  render();
};

const mergePdfs = async () => {
  if (state.items.length < 2) {
    setStatus("Bitte mindestens zwei PDFs hinzufügen.");
    return;
  }

  state.busy = true;
  render();
  setStatus("Seiten werden lokal zusammengeführt …");

  try {
    const merged = await PDFDocument.create();

    for (const item of state.items) {
      const source = await PDFDocument.load(await item.file.arrayBuffer(), { ignoreEncryption: true });
      const indices = source.getPageIndices();
      const pages = await merged.copyPages(source, indices);

      pages.forEach((page) => {
        merged.addPage(page);
      });
    }

    const bytes = await merged.save();
    resetResult();
    const normalizedBytes = new Uint8Array(bytes.buffer, bytes.byteOffset, bytes.byteLength);
    state.resultUrl = URL.createObjectURL(
      new Blob([normalizedBytes.slice().buffer], { type: "application/pdf" })
    );
    state.resultName = `pdfzus-merge-${new Date().toISOString().slice(0, 10)}.pdf`;
    state.resultInfo = `${state.items.length} PDFs lokal kombiniert · ${formatBytes(bytes.length)}`;
    setStatus("Fertig. Die neue PDF steht zum Download bereit.");
  } catch (error) {
    const message = error instanceof Error ? error.message : "Unbekannter Fehler";
    setStatus(`Merge fehlgeschlagen: ${message}`);
  } finally {
    state.busy = false;
    render();
  }
};

input.addEventListener("change", async () => {
  const files = Array.from(input.files ?? []);
  input.value = "";
  await appendFiles(files);
});

dropzone.addEventListener("dragover", (event) => {
  event.preventDefault();
  dropzone.classList.add("is-over");
});

dropzone.addEventListener("dragleave", () => {
  dropzone.classList.remove("is-over");
});

dropzone.addEventListener("drop", async (event) => {
  event.preventDefault();
  dropzone.classList.remove("is-over");
  const files = Array.from(event.dataTransfer?.files ?? []);
  await appendFiles(files);
});

mergeButton.addEventListener("click", async () => {
  await mergePdfs();
});

clearButton.addEventListener("click", () => {
  state.items = [];
  state.busy = false;
  resetResult();
  state.resultInfo = "";
  setStatus("Liste geleert.");
  render();
});

render();
