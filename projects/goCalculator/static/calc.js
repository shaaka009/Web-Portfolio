const numpadbutton = document.getElementById('nums');
const operatorbutton = document.getElementById('operators');
const enter = document.getElementById('enter');
const del = document.getElementById('del');
const screen = document.getElementById('screen');

function expAppend(digit) {

    if (screen.value === '0') {
        screen.value = digit;
    }
    else {
        screen.value += digit;
    }
}

async function sendPackage(expr) {

    const response = await fetch('http://localhost:8000/check', 
        {method: "POST",
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({value: 'hello'})
        });
    const message = await response.text();

    console.log(message);

}

numpadbutton.addEventListener('click', (event) => {

    const clk = event.target.closest('button');
    if (!clk) return;

    const digit = clk.dataset.digit;
    expAppend(digit);

});

operatorbutton.addEventListener('click', (event) => {

    const clk = event.target.closest('button');
    if (!clk) return;

    const digit = clk.dataset.digit;
    if (digit == '␡' || digit == '↵') {
        return;
    }
    expAppend(digit);

});

enter.addEventListener('click', (event) => {

    sendPackage();
    return;

});



del.addEventListener('click', (event) => {

    if (screen.value == '0') return;

    screen.value = screen.value.slice(0, -1);
    if (screen.value == '') {
        screen.value = '0';
    }

});


