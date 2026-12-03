// Builds a QR code locally: the upload address holds a secret code and is never
// sent to an outside service.
import qrcode from 'qrcode-generator'

// The white border scanners need around the code, in modules.
const QUIET = 4

// Returns the side length in modules and an SVG path of the dark ones.
export function qrPath(text) {
  const qr = qrcode(0, 'M') // 0: smallest version that fits
  qr.addData(text)
  qr.make()
  const count = qr.getModuleCount()
  let path = ''
  for (let row = 0; row < count; row++) {
    for (let col = 0; col < count; col++) {
      if (qr.isDark(row, col)) path += `M${col + QUIET} ${row + QUIET}h1v1h-1z`
    }
  }
  return { size: count + 2 * QUIET, path }
}
