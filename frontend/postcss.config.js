import prefixer from 'postcss-prefix-selector'

// Portal Admin dan Takmir memakai nama kelas yang sama (.card, .btn, .sidebar, ...) dengan
// tampilan berbeda dari aplikasi Jamaah. Tiap file CSS portal diberi awalan wrapper-nya
// (.adm / .tk) agar tidak saling menimpa. Hanya file di src/portal/assets yang diproses.
const scope = (prefix, file) =>
  prefixer({
    prefix,
    includeFiles: [file],
    transform(p, selector, prefixed) {
      if (/^(html|body|:root)$/.test(selector.trim())) return p
      return prefixed
    },
  })

export default {
  plugins: [
    scope('.adm', /portal[\\/]assets[\\/]admin\.css$/),
    scope('.tk', /portal[\\/]assets[\\/]takmir\.css$/),
  ],
}
