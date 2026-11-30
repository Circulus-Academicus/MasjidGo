import prefixer from "postcss-prefix-selector";

// Dua portal memakai nama kelas yang sama (.card, .btn, .sidebar, ...) dengan tampilan berbeda.
// Tiap file CSS diberi awalan wrapper-nya agar tidak saling menimpa.
const scope = (prefix, file) =>
  prefixer({
    prefix,
    includeFiles: [file],
    transform(p, selector, prefixed) {
      if (/^(html|body|:root)$/.test(selector.trim())) return p;
      return prefixed;
    },
  });

export default {
  plugins: [scope(".adm", /assets[\\/]admin\.css$/), scope(".tk", /assets[\\/]takmir\.css$/)],
};
