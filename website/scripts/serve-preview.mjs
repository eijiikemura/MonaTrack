// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
import {createServer} from 'node:http';
import {existsSync,statSync,createReadStream} from 'node:fs';
import {resolve,join,extname} from 'node:path';
import {SITE} from '../src/site.mjs';
const root=resolve('dist');
if(!existsSync(join(root,'index.html')))throw new Error('Run npm run build before preview');const base=SITE.base.replace(/\/$/,'');
const mime={'.html':'text/html; charset=utf-8','.js':'text/javascript','.css':'text/css','.json':'application/json','.svg':'image/svg+xml','.png':'image/png','.xml':'application/xml','.txt':'text/plain','.wasm':'application/wasm','.woff2':'font/woff2'};
createServer((req,res)=>{
 if(!['GET','HEAD'].includes(req.method)){res.writeHead(405);return res.end()}
 let path;try{path=decodeURIComponent(new URL(req.url,'http://localhost').pathname)}catch{res.writeHead(400);return res.end()}
 if(base && path==='/'){res.writeHead(302,{Location:base+'/'});return res.end()}
 if(base && path!==base && !path.startsWith(base+'/')){res.writeHead(404);return res.end()}
 let file=resolve(root,path.slice(base.length).replace(/^\//,''));
 if(file!==root && !file.startsWith(root+'/')){res.writeHead(403);return res.end()}
 if(existsSync(file)&&statSync(file).isDirectory())file=join(file,'index.html');
 const found=existsSync(file)&&statSync(file).isFile();if(!found)file=join(root,'404.html');
 res.writeHead(found?200:404,{'Content-Type':mime[extname(file)]||'application/octet-stream','Cache-Control':'no-store'});
 if(req.method==='HEAD')res.end();else createReadStream(file).pipe(res);
}).listen(4328,'127.0.0.1',()=>console.log(`Preview: http://127.0.0.1:4328${base}/`));
