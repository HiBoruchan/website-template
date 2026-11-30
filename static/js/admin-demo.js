const editor = document.querySelector('#demo-editor');
editor.addEventListener('submit', (event) => {
  event.preventDefault();
  const fields = new FormData(editor);
  document.querySelectorAll('[data-preview]').forEach((element) => {
    element.textContent = fields.get(element.dataset.preview);
  });
  document.querySelector('#demo-status').textContent = '预览已更新';
});
