import { type Attempt, audioUrl, getAttempts, getScenarios, type Scenario, submit } from "./api";
import { toWav } from "./wav";

const $ = <T extends HTMLElement>(id: string) => document.getElementById(id) as T;
const el = (tag: string, text: string, className = "") => {
  // textContent, never innerHTML: a transcript must not be able to inject markup.
  const node = document.createElement(tag);
  node.textContent = text;
  node.className = className;
  return node;
};

let scenarios: Scenario[] = [];
let current: Scenario;
let recorder: MediaRecorder | null = null;

function show(scenario: Scenario) {
  current = scenario;
  $("title").textContent = scenario.title;
  $("callsign").textContent = scenario.callsign;
  $("clearance").textContent = scenario.clearance;
  $("result").replaceChildren();
  $("status").textContent = "";
  $("scenarios").replaceChildren(
    ...scenarios.map((s) => {
      const button = el("button", s.title);
      button.onclick = () => show(s);
      button.setAttribute("aria-pressed", String(s === scenario));
      return button;
    }),
  );
}

function showResult(a: Attempt) {
  const list = el("ul", "");
  list.append(
    ...a.results.map((r) =>
      el("li", `${r.ok ? "Correct" : "Missed"}: ${r.label}`, r.ok ? "ok" : "bad")),
  );
  $("result").replaceChildren(
    el("h3", `${a.passed ? "Readback correct" : "Say again"}, ${a.score}%`, a.passed ? "ok" : "bad"),
    el("p", `Heard: ${a.transcript}`),
    list,
    el("p", a.feedback),
    el("small", a.source === "ai" ? "Coaching text by AI. Score by rules." : "Coaching text by rules."),
  );
}

async function showHistory() {
  const attempts = await getAttempts();
  $("history").replaceChildren(
    ...attempts.map((a) => {
      const title = scenarios.find((s) => s.id === a.scenario_id)?.title ?? a.scenario_id;
      return el("li", `${title}: ${a.score}%`, a.passed ? "ok" : "bad");
    }),
  );
}

async function run(message: string, work: () => Promise<void>) {
  $("status").textContent = message;
  try {
    await work();
    if ($("status").textContent === message) $("status").textContent = "";
  } catch (e) {
    $("status").textContent = e instanceof Error ? e.message : "Something went wrong";
  }
}

const check = (readback: Blob | string) =>
  run("Checking your readback...", async () => {
    showResult(await submit(current.id, readback));
    await showHistory();
  });

$("play").onclick = () => run("Playing...", () => new Audio(audioUrl(current.id)).play());

$("record").onclick = () => {
  if (recorder) return recorder.stop();
  void run("Recording. Press stop when you finish.", async () => {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    const chunks: Blob[] = [];
    const active = new MediaRecorder(stream);
    recorder = active;
    $("record").textContent = "Stop recording";
    active.ondataavailable = (e) => chunks.push(e.data);
    const stopped = new Promise((resolve) => (active.onstop = resolve));
    active.start();
    await stopped;
    stream.getTracks().forEach((t) => t.stop());
    recorder = null;
    $("record").textContent = "Start recording";
    await check(await toWav(new Blob(chunks, { type: active.mimeType })));
  });
};

$("typed").onsubmit = (e) => {
  e.preventDefault();
  void check($<HTMLInputElement>("text").value);
};

void run("Loading...", async () => {
  scenarios = await getScenarios();
  show(scenarios[0]);
  await showHistory();
});
