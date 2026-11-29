declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetSnapshot(): Promise<any>;
          AddPaths(paths: string[]): Promise<number>;
          TogglePause(): Promise<boolean>;
          ClearCompleted(): Promise<void>;
          CancelTask(id: string): Promise<void>;
          RetryTask(id: string): Promise<void>;
        };
      };
    };
  }
}

async function refresh() {
  const api = window.go?.main?.App;
  if (!api) return;
  const snap = await api.GetSnapshot();
  const btnPause = document.getElementById('btnPause');
  if (btnPause) btnPause.textContent = snap.is_paused ? '▶ Resume' : '⏸ Pause';

  const q = ((document.getElementById('txtFilter') as HTMLInputElement)?.value || '').toLowerCase();
  const allTasks = snap.tasks || [];
  const tasks = allTasks.filter((t: any) => !q || t.filename.toLowerCase().includes(q) || t.status.toLowerCase().includes(q));
  const pending = allTasks.filter((t: any) => t.status === 'Pending').length;
  const proc = allTasks.filter((t: any) => t.status === 'Processing').length;
  const done = allTasks.filter((t: any) => t.status === 'Completed').length;

  const lblBatch = document.getElementById('lblBatch');
  if (lblBatch) lblBatch.textContent = `📊 Queue: ${allTasks.length} items (${pending} pending • ${proc} processing • ${done} completed)`;

  const tbody = document.getElementById('tbody');
  if (tbody) {
    tbody.innerHTML = tasks
      .map(
        (t: any) => `
      <tr>
        <td title="${t.path}">${t.filename}</td>
        <td>${t.size_str}</td>
        <td>${t.duration_str}</td>
        <td><div class="bar"><div style="width:${t.pct}%"></div></div></td>
        <td>${t.elapsed}</td>
        <td>${t.status} (${t.pct}%)</td>
        <td class="row">
          <button onclick="window.__retryTask('${t.id}')">🔄</button>
          <button class="danger" onclick="window.__cancelTask('${t.id}')">✕</button>
        </td>
      </tr>`
      )
      .join('');
  }
  const liveBox = document.getElementById('liveBox');
  const chkAutoScroll = document.getElementById('chkAutoScroll') as HTMLInputElement | null;
  if (liveBox && snap.live_lines?.length) {
    const newText = snap.live_lines.join('\n');
    if (liveBox.textContent !== newText) {
      const prevTop = liveBox.scrollTop;
      liveBox.textContent = newText;
      if (!chkAutoScroll || chkAutoScroll.checked) {
        liveBox.scrollTop = liveBox.scrollHeight;
      } else {
        liveBox.scrollTop = prevTop;
      }
    }
  }
}

(window as any).__retryTask = async (id: string) => {
  await window.go?.main?.App?.RetryTask(id);
  refresh();
};
(window as any).__cancelTask = async (id: string) => {
  await window.go?.main?.App?.CancelTask(id);
  refresh();
};

document.getElementById('btnAdd')?.addEventListener('click', async () => {
  const el = document.getElementById('txtPath') as HTMLInputElement;
  if (!el?.value.trim()) return;
  await window.go?.main?.App?.AddPaths([el.value.trim()]);
  el.value = '';
  refresh();
});
document.getElementById('btnPause')?.addEventListener('click', async () => {
  await window.go?.main?.App?.TogglePause();
  refresh();
});
document.getElementById('btnClear')?.addEventListener('click', async () => {
  await window.go?.main?.App?.ClearCompleted();
  refresh();
});
document.getElementById('txtFilter')?.addEventListener('input', refresh);

refresh();
setInterval(refresh, 1500);
