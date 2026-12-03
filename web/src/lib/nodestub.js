// Leerer Ersatz für Node-Module, die kdbxweb nur ohne Browser braucht ('crypto' und
// '@xmldom/xmldom'): im Browser nimmt kdbxweb WebCrypto, DOMParser und XMLSerializer. So landet
// der XML-Leser für Node nicht im gebauten Frontend (vite.config.js, nur außerhalb der Tests).
export default {}
