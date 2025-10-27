// ================= API =================
const API = {
    async health(){
        const r = await fetch('/api/health');
        return r.ok
    },
    async create(sizeX, sizeY, mines){
        const r = await fetch('/api/game', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({sizeX, sizeY, mines})});
        if(!r.ok) throw await r.json().catch(()=>({status:r.status}))
        return r.json(); // MoveResponse
    },
    async get(id){
        const r = await fetch(`/api/game?id=${encodeURIComponent(id)}`);
        if(!r.ok) throw await r.json().catch(()=>({status:r.status}))
        return r.json();
    },
    async tap(id, x, y){
        const r = await fetch(`/api/game/tap?id=${encodeURIComponent(id)}`, {method:'PUT', headers:{'Content-Type':'application/json'}, body: JSON.stringify({x, y})});
        if(!r.ok) throw await r.json().catch(()=>({status:r.status}))
        return r.json(); // MoveResponse
    },
    async flag(id, x, y){
        const r = await fetch(`/api/game/flag?id=${encodeURIComponent(id)}`, {method:'PUT', headers:{'Content-Type':'application/json'}, body: JSON.stringify({x, y})});
        if(!r.ok) throw await r.json().catch(()=>({status:r.status}))
        return r.json(); // MoveResponse
    },
    async remove(id){
        const r = await fetch(`/api/game?id=${encodeURIComponent(id)}`, {method:'DELETE'});
        return r.ok
    }
}

// ============== State/Helpers ==============
let current = null // { id, sizeX, sizeY, minesAmount, field }
let status = 'continue' // continue | win | lose
let longPressTimer = null

// DOM refs (только getElementById)
const elHealth     = document.getElementById('health')
const elGameStatus = document.getElementById('gameStatus')
const elBoard      = document.getElementById('board')
const elMinesLeft  = document.getElementById('minesLeft')
const elGameId     = document.getElementById('gameId')
const elFlagMode   = document.getElementById('flagMode')
const elToast      = document.getElementById('toast')
const elSizeX      = document.getElementById('sizeX')
const elSizeY      = document.getElementById('sizeY')
const elMines      = document.getElementById('mines')
const btnNewGame   = document.getElementById('newGame')
const btnReset     = document.getElementById('resetBtn')

function toast(msg){ elToast.textContent = msg; elToast.classList.add('show'); setTimeout(()=>elToast.classList.remove('show'), 1700) }
function saveId(id){ localStorage.setItem('ms_id', id) }
function loadId(){ return localStorage.getItem('ms_id') }
function clearId(){ localStorage.removeItem('ms_id') }

function computeMinesLeft(){
    if(!current) return '—'
    let flags = 0
    for(let y=0;y<current.sizeY;y++)
        for(let x=0;x<current.sizeX;x++)
            if(current.field[y][x].isFlag) flags++
    return Math.max(0, current.minesAmount - flags)
}

function setStatusBadge(s){
    status = s
    elGameStatus.style.display = 'inline-block'
    elGameStatus.className = 'badge ' + (s==='win' ? 'ok' : s==='lose' ? 'warn' : 'info')
    elGameStatus.textContent = s==='continue' ? 'Игра' : s==='win' ? 'Победа' : 'Поражение'
}

function applyState(resp){
    const {state, status} = resp
    current = state
    setStatusBadge(status)
    elGameId.textContent = state.id
    elMinesLeft.textContent = computeMinesLeft()
    renderBoard()
}

// ================= Rendering =================
function renderBoard(){
    if(!current){ elBoard.innerHTML=''; return }
    elBoard.style.gridTemplateColumns = `repeat(${current.sizeX}, 36px)`
    elBoard.innerHTML = ''
    for(let y=0; y<current.sizeY; y++){
        for(let x=0; x<current.sizeX; x++){
            const cell = current.field[y][x]
            const btn = document.createElement('button')
            btn.className = 'cell'
            btn.dataset.x = x
            btn.dataset.y = y
            btn.setAttribute('aria-label', `cell ${x},${y}`)

            if(cell.isVisible){
                btn.classList.add('open')
                if(cell.value > 0){ btn.textContent = String(cell.value) }
            } else {
                if(cell.isFlag){ btn.classList.add('flag'); btn.textContent = '⛳' }
            }

            btn.addEventListener('click', onCellClick)
            btn.addEventListener('contextmenu', onCellRightClick)
            btn.addEventListener('touchstart', (e)=>{ longPressTimer = setTimeout(()=>{ e.preventDefault(); flagCell(btn) }, 420) }, {passive:false})
            btn.addEventListener('touchend', ()=>{ clearTimeout(longPressTimer) })

            elBoard.appendChild(btn)
        }
    }
}

// ============== Interaction ==============
async function onCellClick(e){
    const btn = e.currentTarget
    const x = +btn.dataset.x, y = +btn.dataset.y
    if(!current || status!=='continue') return
    if(elFlagMode.checked) return flagCell(btn)
    try{
        const r = await API.tap(current.id, x, y)
        applyState(r)
        if(r.status==='lose'){ toast('💥 Поражение') }
    }catch(err){ toast('Ошибка хода') }
}

async function onCellRightClick(e){
    e.preventDefault()
    const btn = e.currentTarget
    return flagCell(btn)
}

async function flagCell(btn){
    const x = +btn.dataset.x, y = +btn.dataset.y
    if(!current || status!=='continue') return
    try{
        const r = await API.flag(current.id, x, y)
        applyState(r)
        if(r.status==='win'){ toast('🏆 Победа!') }
    }catch(err){ toast('Ошибка флага') }
}

// ============== Controls ==============
btnNewGame.addEventListener('click', async()=>{
    const sizeX = +elSizeX.value || 10
    const sizeY = +elSizeY.value || 10
    const mines = +elMines.value || 10
    try{
        const r = await API.create(sizeX, sizeY, mines)
        applyState(r)
        saveId(r.state.id)
        toast('Игра создана')
    }catch(err){ toast(err?.status || 'Не удалось создать игру') }
})

btnReset.addEventListener('click', async()=>{
    if(current){ await API.remove(current.id).catch(()=>{}) }
    current = null; clearId(); status='continue'; elBoard.innerHTML=''; elGameId.textContent='—'; elMinesLeft.textContent='—'; setStatusBadge('continue')
    toast('Сброшено')
})

// ============== Bootstrap ==============
;(async function init(){
    try{
        const ok = await API.health()
        elHealth.textContent = ok ? 'API: OK' : 'API: недоступно'
        elHealth.className = 'badge ' + (ok ? 'ok':'warn')
    }catch{ elHealth.textContent='API: ошибка'; elHealth.className='badge warn' }

    const id = loadId()
    if(id){
        try{ const r = await API.get(id); applyState(r) } catch{ clearId() }
    }
})();
