// 添加拖拽上传功能
const mainContent = document.querySelector('.main-content');
mainContent.addEventListener('dragover', (e) => {
    e.preventDefault();
    mainContent.style.background = '#e8f0fe';
});
mainContent.addEventListener('dragleave', () => {
    mainContent.style.background = '';
});
mainContent.addEventListener('drop', async (e) => {
    e.preventDefault();
    mainContent.style.background = '';
    const files = e.dataTransfer.files;
    for (let file of files) {
        const formData = new FormData();
        formData.append('file', file);
        formData.append('path', currentPath);
        await fetch('/upload', {method: 'POST', body: formData});
    }
    loadFiles();
    alert('上传完成！');
});
