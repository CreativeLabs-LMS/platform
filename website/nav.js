(function () {
  var toggle = document.querySelector('.nav-toggle')
  var menu = document.getElementById('nav-menu')
  if (!toggle || !menu) return

  function setOpen(open) {
    menu.classList.toggle('open', open)
    toggle.setAttribute('aria-expanded', open ? 'true' : 'false')
    toggle.setAttribute('aria-label', open ? 'Close menu' : 'Open menu')
    document.body.classList.toggle('nav-open', open)
  }

  toggle.addEventListener('click', function () {
    setOpen(!menu.classList.contains('open'))
  })

  menu.querySelectorAll('a').forEach(function (link) {
    link.addEventListener('click', function () {
      setOpen(false)
    })
  })

  window.addEventListener('resize', function () {
    if (window.innerWidth > 768) setOpen(false)
  })
})()
