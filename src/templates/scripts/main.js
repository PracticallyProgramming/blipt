const mainDiv = document.getElementById('main')
const mapContainer = document.getElementById('mapContainer')
const map = document.getElementById('mapImg')
const zoomIn = document.getElementById('zoomIn')
const zoomOut = document.getElementById('zoomOut')
const reset = document.getElementById('reset')

var manifest
var currentZoom = 100

async function init() {

    response = await fetch('/api/blips', {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    })

    json = await response.json()
    try {
        manifest = json.payload
        console.log(manifest)
        mapBlips()
    } catch (TypeError) {
        console.log('Error retrieving world manifest.')
    }

}

function mapBlips() {
    manifest.blips.forEach(blip => {
        blip.X
    });
}

function plusZoom() {
    currentZoom += 10
    if (currentZoom == 100) {
        map.style.width = currentZoom + '%'
    } else {
        map.style.width = currentZoom + 'vw'
    }
    setBorders()
}

function minusZoom() {
    currentZoom -= 10
    if (currentZoom == 100) {
        map.style.width = currentZoom + '%'
    } else {
        map.style.width = currentZoom + 'vw'
    }
    setBorders()
}

function resetZoom() {
    currentZoom = 100
    map.style.width = currentZoom + '%'
    setBorders()
}

function setBorders() {
    // if (currentZoom > 100) {
    //     console.log('in')
    //     mainDiv.style.width = '100%'
    // } else {
    //     mainDiv.style.width = '100vw'
    // }

    if(currentZoom != 100) {
        map.style.borderStyle = 'solid'
    } else {
        map.style.borderStyle = 'none'
    }
}

function showCoordinates(event) {
    console.log(event.pageX, event.pageY)
    console.log(map.clientWidth, map.clientHeight)
    console.log('Scale factor = ', map.clientWidth / manifest.width)
}

zoomIn.addEventListener('click', plusZoom)
zoomOut.addEventListener('click', minusZoom)
reset.addEventListener('click', resetZoom)
addEventListener('load', init)
// addEventListener('click', showCoordinates)