function renderFiles(files){
const html=files.map(f=>{
const icon=f.isDir?'📁':getFileIcon(f.name);
return '<div class="file-item" ondblclick="openItem(\''+f.name+'\','+f.isDir+')" draggable="'+(!f.isDir)+'" ondragstart="dragStart(event,\''+f.name+'\')" ondragover="dragOver(event,'+f.isDir+')" ondrop="dropFile(event,\''+f.name+'\','+f.isDir+')">'+
'<input type="checkbox" value="'+f.name+'" onclick="event.stopPropagation()">'+
'<div class="file-icon">'+icon+'</div>'+
'<div class="file-info">'+
'<div class="file-name">'+f.name+'</div>'+
'<div class="file-meta">'+
'<span>'+(f.isDir?'文件夹':formatSize(f.size))+'</span>'+
'<span>'+new Date(f.mtime*1000).toLocaleString()+'</span>'+
'</div></div></div>';
}).join('');
document.getElementById('fileList').innerHTML=html||'<p style="padding:20px;text-align:center;color:#999">暂无文件</p>';
}
function openItem(name,isDir){
if(isDir){currentPath=currentPath?currentPath+'/'+name:name;loadFiles();}
else{window.open('/preview/'+(currentPath?currentPath+'/':'')+encodeURIComponent(name));}
}
