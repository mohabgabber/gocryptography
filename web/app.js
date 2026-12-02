'use strict';

const form = document.querySelector('#cipher');
const fields = form.elements;
const status = document.querySelector('#status');
const output = document.querySelector('#result');
const trace = document.querySelector('#trace');
const button = form.querySelector('button');

fields.method.addEventListener('change', () => {
  const usesKey = fields.method.value === 'vigenere';
  document.querySelector('#key').hidden = !usesKey;
  document.querySelector('#shift').hidden = usesKey;
  fields.key.disabled = !usesKey;
  fields.shift.disabled = usesKey;
});

form.addEventListener('submit', async (event) => {
  event.preventDefault();
  status.textContent = 'Transforming…';
  button.disabled = true;
  try {
    const response = await fetch('/api/transform', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({
        method: fields.method.value,
        operation: fields.operation.value,
        text: fields.text.value,
        shift: Number(fields.shift.value),
        key: fields.key.value,
      }),
    });
    const result = await response.json();
    if (!response.ok) throw new Error(result.error);
    output.value = result.text;
    const items = (result.steps ?? []).map((step) => {
      const item = document.createElement('li');
      const visible = (character) => character.trim() || '␣';
      item.textContent = visible(step.input) + ' → ' + visible(step.output);
      if (step.letter) item.classList.add('mapped');
      return item;
    });
    trace.replaceChildren(...items);
    status.textContent = items.length === 120 ? 'Showing up to 120 characters.' : 'Done.';
  } catch (error) {
    output.value = '';
    trace.replaceChildren();
    status.textContent = error.message;
  } finally {
    button.disabled = false;
  }
});

fields.method.dispatchEvent(new Event('change'));
form.requestSubmit();
