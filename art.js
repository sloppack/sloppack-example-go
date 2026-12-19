const slider = document.querySelector('input')
const readout = document.querySelector('output')
function draw() {
  const value = slider.valueAsNumber
  readout.value = String(value)
  document.querySelectorAll('rect').forEach((frame, i) => {
    frame.setAttribute('transform', 'rotate(' + i * (value - 50) / 10 + ')')
  })
}
slider.oninput = draw
draw()
