        function updateBreadcrumb() {
            const parts = currentPath.split('/').filter(p => p);
            let html = '<a href="javascript:void(0)" onclick="goToPath(\'\')">📂 全部文件</a>';
            let path = '';
            parts.forEach(part => {
                path += (path ? '/' : '') + part;
                html += ' / <a href="javascript:void(0)" onclick="goToPath(\'' + path + '\')">' + part + '</a>';
            });
            document.getElementById('breadcrumb').innerHTML = html;
        }
        
        function goToPath(path) {
            currentPath = path;
            loadFiles();
        }
