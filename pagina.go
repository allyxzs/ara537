package main

// Bilheteria: letreiro com lâmpadas, cartazes na parede e ingresso picotado.
const paginaHTML = `<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 537 — Cinema · Bilheteria</title><style>
*{box-sizing:border-box}body{margin:0;background:#241016;color:#f3e2c7;font-family:Georgia,serif}
.parede{max-width:980px;margin:0 auto;padding:18px}
.letreiro{background:#3d0f16;border:4px solid #e8a33d;border-radius:14px;text-align:center;padding:14px 10px 18px;position:relative;box-shadow:0 10px 30px #0009}
.lampadas{display:flex;justify-content:space-between;padding:0 6px}
.lampadas i{width:13px;height:13px;border-radius:50%;background:#ffd98a;box-shadow:0 0 12px #ffd98a;animation:pisca 1.2s infinite alternate}
.lampadas i:nth-child(even){animation-delay:.6s}
@keyframes pisca{from{opacity:.25}to{opacity:1}}
h1{margin:8px 0 2px;font-size:44px;letter-spacing:6px;color:#ffd98a;text-shadow:0 2px 0 #7a1620}
.sub{font-style:italic;color:#e8c9a0}
h2{letter-spacing:3px;font-size:15px;text-transform:uppercase;color:#e8a33d;margin:26px 0 10px}
.cartazes{display:grid;grid-template-columns:repeat(auto-fill,minmax(150px,1fr));gap:14px}
.cartaz{border:3px solid #f3e2c7;border-radius:4px;padding:12px 10px;min-height:190px;display:flex;flex-direction:column;justify-content:space-between;box-shadow:4px 5px 0 #0007;transform:rotate(-.6deg)}
.cartaz:nth-child(even){transform:rotate(.7deg)}
.cartaz .genero{font-family:monospace;font-size:11px;letter-spacing:2px;text-transform:uppercase;opacity:.85}
.cartaz .titulo{font-size:21px;line-height:1.15;font-weight:bold}
.cartaz .rodape{font-family:monospace;font-size:12px}
.selo{align-self:flex-start;background:#f3e2c7;color:#3d0f16;font-family:monospace;font-size:11px;padding:2px 7px;border-radius:9px}
.balcao{display:grid;grid-template-columns:1fr 330px;gap:18px;align-items:start}
@media(max-width:760px){.balcao{grid-template-columns:1fr}}
.guiche{background:#2e141b;border:2px solid #e8a33d55;border-radius:10px;padding:16px}
label{font-family:monospace;font-size:13px;display:block;margin:10px 0 4px}
input,select{width:100%;padding:9px;border-radius:6px;border:1px solid #e8a33d;background:#171114;color:#f3e2c7;font-size:16px}
button{margin-top:14px;width:100%;padding:12px;background:#b3232a;color:#fff;border:0;border-radius:8px;font-family:Georgia,serif;font-size:17px;letter-spacing:2px;cursor:pointer}
button:hover{background:#d12b33}
.ingresso{background:#f6e7c8;color:#3d2a14;border-radius:6px;padding:16px;position:relative;font-family:monospace;box-shadow:4px 5px 0 #0007}
.ingresso:before{content:"";position:absolute;left:0;right:0;top:52px;border-top:2px dashed #b3232a}
.ingresso h3{margin:0 0 22px;text-align:center;letter-spacing:3px;color:#b3232a}
.ingresso li{margin:5px 0}
.resumo{font-family:monospace;font-size:14px;line-height:1.7}
footer{margin:28px 0 8px;font-size:13px;color:#c9a97e;font-style:italic}
</style></head><body><div class="parede">
<div class="letreiro"><div class="lampadas" id="lampadas"></div>
<h1>CINEMA</h1><div class="sub">ARA 537 · sua bilheteria pessoal — catálogo local, sem streaming, sem nuvem</div>
<div class="lampadas" id="lampadas2"></div></div>

<h2>Em cartaz na sua lista</h2><div class="cartazes" id="cartazes">carregando…</div>

<div class="balcao"><div>
<h2>Guichê da maratona</h2><div class="guiche">
<p>Quanto tempo você tem? A bilheteria monta a combinação de maior nota total que cabe no seu tempo (mochila exata, calculada aqui na sua máquina).</p>
<label>Tempo disponível (minutos)</label><input id="minutos" type="number" value="300" min="0" max="10000">
<label>Gênero (opcional)</label><select id="genero"><option value="">todos</option></select>
<button id="comprar">EMITIR INGRESSO DA MARATONA</button>
<p class="resumo" id="resumo"></p></div></div>
<div><h2>Seu ingresso</h2><div class="ingresso" id="ingresso">
<h3>★ INGRESSO ★</h3><div id="ingresso-corpo">Escolha o tempo e emita o ingresso.</div></div></div>
</div>
<footer>Dados de exemplo locais e editáveis (exemplo/catalogo.json). Nenhuma integração com serviços de streaming e nenhuma recomendação de IA: score e maratona são contas determinísticas sobre a sua lista.</footer>
</div><script>
const cores={drama:'#5b2333',ficção:'#1d3a5f',animação:'#2e6f5e',comédia:'#a35b12',faroeste:'#6b4423',romance:'#7a2e4d'};
for(const id of['lampadas','lampadas2']){const el=document.getElementById(id);for(let i=0;i<18;i++)el.appendChild(document.createElement('i'));}
let catalogo=[];
fetch('/api/catalogo').then(r=>r.json()).then(d=>{
 catalogo=d.titulos;
 document.getElementById('cartazes').innerHTML=catalogo.map(t=>
  '<article class="cartaz" style="background:'+(cores[t.genero]||'#444')+'">'+
  '<div><div class="genero">'+t.genero+' · '+t.ano+'</div><div class="titulo">'+t.titulo+'</div></div>'+
  '<span class="selo">'+t.status+'</span>'+
  '<div class="rodape">'+(t.tipo==='serie'?t.episodios+' ep × '+t.duracaoMin+'min':t.duracaoMin+' min')+' · nota '+t.nota.toFixed(1)+'</div></article>').join('');
 const gens=[...new Set(catalogo.map(t=>t.genero))].sort();
 document.getElementById('genero').innerHTML='<option value="">todos</option>'+gens.map(g=>'<option>'+g+'</option>').join('');
 const e=d.estatisticas;
 document.getElementById('resumo').textContent=e.total+' títulos · '+e.assistidos+' assistidos · nota média '+e.notaMediaVistos.toFixed(2)+' · faltam '+e.minutosRestantes+' min';
});
document.getElementById('comprar').onclick=async()=>{
 const body={minutos:+document.getElementById('minutos').value,genero:document.getElementById('genero').value};
 const m=await(await fetch('/api/maratona',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})).json();
 document.getElementById('ingresso-corpo').innerHTML=
  '<p>Sessão de '+m.orcamentoMin+' min'+(m.genero?' · '+m.genero:'')+'</p><ol>'+
  m.titulos.map(t=>'<li>'+t+'</li>').join('')+'</ol>'+
  '<p>Total '+m.minutos+' min · sobra '+m.sobraMin+' min<br>Nota somada '+m.notaTotal.toFixed(1)+'</p>'+
  '<p style="text-align:center">✂ - - - destaque aqui - - - ✂</p>';
};
</script></body></html>`
