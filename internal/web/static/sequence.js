const pausePanel = document.querySelector('[data-wait]');
if (pausePanel) {
  const end = Date.now() + Number(pausePanel.dataset.wait) * 1000;
  const seconds = document.querySelector('#seconds');
  function countdown() {
    const left = Math.ceil((end - Date.now()) / 1000);
    if (left <= 0) { window.location.replace('/sequence'); return; }
    seconds.textContent = left;
    setTimeout(countdown, 1000);
  }
  countdown();
} else {
  startChallenge();
}

function startChallenge() {
  const sheet = document.querySelector('#sheet');
  const screenCanvas = document.querySelector('canvas');
  const ctx = screenCanvas.getContext('2d');
  const play = document.querySelector('#play');
  const position = document.querySelector('#position');
  const buttons = [...document.querySelectorAll('#choices button')];
  const slots = [...document.querySelectorAll('.slot')];
  const undo = document.querySelector('#undo');
  const retry = document.querySelector('#retry');
  const next = document.querySelector('#next');
  const result = document.querySelector('#result');
  const picks = [];
  let animation, started = false, locked = false;

  function draw(row, col) {
    const {width, height} = screenCanvas;
    ctx.drawImage(sheet, col * width, row * height, width, height, 0, 0, width, height);
  }

  function stopPlayback() {
    cancelAnimationFrame(animation);
    ctx.clearRect(0, 0, screenCanvas.width, screenCanvas.height);
    play.textContent = 'Посмотреть ещё раз';
    position.textContent = '';
  }

  function playback() {
    cancelAnimationFrame(animation);
    const startedAt = performance.now();
    // Two cycles per symbol, followed by a short gap to mark the transition.
    function tick(now) {
      const step = Math.floor((now - startedAt) / 120);
      const row = Math.floor(step / 18);
      if (row >= 3) { stopPlayback(); return; }
      position.textContent = (row + 1) + ' из 3';
      if (step % 18 < 16) draw(row, step % 18 % 8);
      else ctx.clearRect(0, 0, screenCanvas.width, screenCanvas.height);
      animation = requestAnimationFrame(tick);
    }
    play.textContent = 'С начала';
    tick(startedAt);
    started = true;
    update();
  }

  function update() {
    for (const [i, slot] of slots.entries()) {
      if (i < picks.length) {
        const button = buttons.find(b => b.value === picks[i]);
        const icon = button.querySelector('img').cloneNode();
        icon.alt = button.textContent.trim();
        slot.replaceChildren(icon);
      } else slot.textContent = i + 1;
    }
    for (const button of buttons) button.disabled = !started || locked || picks.includes(button.value);
    undo.hidden = locked || !picks.length;
  }

  async function submit() {
    locked = true;
    retry.hidden = true;
    stopPlayback();
    play.disabled = true;
    update();
    result.textContent = 'Проверяем…';
    const form = new URLSearchParams({id: document.querySelector('main').dataset.id});
    for (const pick of picks) form.append('pick', pick);
    try {
      const response = await fetch('/sequence/verify', {method:'POST', body:form});
      if (response.status === 429) {
        window.location.replace('/sequence');
        return;
      }
      if (response.status === 410) {
        result.textContent = 'Попытка истекла или уже завершена.';
      } else {
        if (!response.ok) throw new Error('verify');
        const {correct} = await response.json();
        if (!correct) {
          window.location.replace('/sequence');
          return;
        }
        result.textContent = 'Верно!';
      }
      next.hidden = false;
    } catch {
      result.textContent = 'Не удалось получить ответ сервера.';
      retry.hidden = false;
    }
  }

  for (const button of buttons) {
    button.addEventListener('click', () => {
      if (locked || button.disabled) return;
      picks.push(button.value);
      update();
      if (picks.length === 3) submit();
    });
  }
  undo.addEventListener('click', () => { picks.pop(); update(); });
  play.addEventListener('click', playback);
  retry.addEventListener('click', submit);
  sheet.decode().then(() => { draw(0, 0); play.disabled = false; }).catch(() => {
    result.textContent = 'Не удалось загрузить ролик.';
    next.hidden = false;
  });
}
