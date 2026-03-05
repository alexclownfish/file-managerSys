        function renderFiles(files) {
            const html = files.map(f => {
                const icon = f.isDir ? '📁' : getFileIcon(f.name);
                return 
                    <div class="file-item" ondblclick="openFile(' + f.name + ',  + f.isDir + )">
                        <input type="checkbox" value=" + f.name + ">
                        <div class="file-icon"> + icon + </div>
                        <div class="file-info">
                            <div class="file-name"> + f.name + </div>
                            <div class="file-meta">
                                <span> + (f.isDir ? '-' : formatSize(f.size)) + </span>
                                <span> + new Date(f.mtime * 1000).toLocaleString() + </span>
                            </div>
                        </div>
                    </div>
                ;
            }).join('');
            document.getElementById('fileList').innerHTML = html || '<p style="padding:20px;text-align:center;color:#999">暂无文件</p>';
        }
