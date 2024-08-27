function sendData(data, type) {
    console.log(data);
    url = document.URL.split("/");

    var xhr = new XMLHttpRequest();
    xhr.open("POST", "/" + type + "/" + url[url.length -1], true);
    xhr.setRequestHeader('Content-Type', 'application/json');
    xhr.send(JSON.stringify(data));
}

function throttle(func, limit) {
    let lastFunc;
    let lastRan;
    return function(...args) {
        const context = this;
        if (!lastRan) {
            func.apply(context, args);
            lastRan = Date.now();
        } else {
            clearTimeout(lastFunc);
            lastFunc = setTimeout(function() {
                if (Date.now() - lastRan >= limit) {
                    func.apply(context, args);
                    lastRan = Date.now();
                }
            }, limit - (Date.now() - lastRan));
        }
    };
}
function sendMousePos(e) {
    rect = scr.getBoundingClientRect();
    pos = {
        x: (e.clientX - rect.x) / rect.width,
        y: (e.clientY - rect.y) / rect.height
    }

    sendData(pos, "mouse");
}

function sendClick(e, state) {
    sendData({action:"click", state:state, data:e.button.toString()}, "action");
}
function sendKey(e, state) {
    sendData({action:"key", state:state, data:e.key.startsWith("Numpad") ? e.code : e.key}, "action");
}


window.addEventListener("load", _ => {
    const scr = document.getElementById("scr");

    // Mouse events
    scr.onmousemove = throttle(sendMousePos, 50); // 50ms -> ~20 times a sec
    scr.onmousedown = function(e) {
        sendMousePos(e);
        sendClick(e, "down");
    }
    scr.onmouseup = function(e) {
        sendMousePos(e);
        sendClick(e, "up");
    }
    scr.onwheel = function(e) {
        sendMousePos(e);

        var state;
        var delta;
        if (e.deltaY != 0) {
            state = e.deltaY > 0 ? "down" : "up"
            delta = Math.abs(e.deltaY)
        } else if (e.deltaX != 0) {
            state = e.deltaX > 0 ? "right" : "left"
            delta = Math.abs(e.deltaX)
        }

        sendData({action:"wheel", state: state, data:Math.ceil(delta/100).toString()}, "action");
    }


    // Keyboard events
    document.onkeydown = function(e) {
        sendKey(e, "down");
        return false;
    }
    document.onkeyup = function(e) {
        sendKey(e, "up");
        return false;
    }

})