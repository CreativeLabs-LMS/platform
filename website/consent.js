(function () {
  var KEY = 'cl_consent'
  var banner = document.getElementById('consent-banner')
  if (!banner) return
  if (localStorage.getItem(KEY)) {
    banner.remove()
    return
  }
  banner.classList.add('show')
  document.getElementById('consent-accept').addEventListener('click', function () {
    localStorage.setItem(KEY, '1')
    banner.remove()
  })
})()
