/**
 * 🔒 Utilitas Enkripsi Password MD5 (RFC 1321)
 *
 * Sesuai standar skill/humanize_codebase_guide.md:
 * - Menjelaskan "Why": Mengamankan transmisi password login agar tidak dikirim dalam format plain-text.
 * - Self-documenting functions dengan tipe data TypeScript eksplisit.
 */

/**
 * Operasi penjumlahan 32-bit dengan rotasi overflow yang aman.
 */
function add32(x: number, y: number): number {
  const low = (x & 0xffff) + (y & 0xffff);
  const high = (x >> 16) + (y >> 16) + (low >> 16);
  return (high << 16) | (low & 0xffff);
}

/**
 * Operasi rotasi bit ke kiri (bit-wise left rotation).
 */
function rotateLeft(value: number, count: number): number {
  return (value << count) | (value >>> (32 - count));
}

/**
 * Fungsi transformasi per-ronde MD5.
 */
function transformRound(q: number, a: number, b: number, x: number, s: number, t: number): number {
  return add32(rotateLeft(add32(add32(a, q), add32(x, t)), s), b);
}

function roundF(a: number, b: number, c: number, d: number, x: number, s: number, t: number): number {
  return transformRound((b & c) | (~b & d), a, b, x, s, t);
}

function roundG(a: number, b: number, c: number, d: number, x: number, s: number, t: number): number {
  return transformRound((b & d) | (c & ~d), a, b, x, s, t);
}

function roundH(a: number, b: number, c: number, d: number, x: number, s: number, t: number): number {
  return transformRound(b ^ c ^ d, a, b, x, s, t);
}

function roundI(a: number, b: number, c: number, d: number, x: number, s: number, t: number): number {
  return transformRound(c ^ (b | ~d), a, b, x, s, t);
}

/**
 * Mengonversi string UTF-8 menjadi array 32-bit integer.
 */
function stringToBinaryBlocks(input: string): number[] {
  const blocks: number[] = [];
  const mask = (1 << 8) - 1;
  const lengthInBits = input.length * 8;

  for (let i = 0; i < lengthInBits; i += 8) {
    blocks[i >> 5] |= (input.charCodeAt(i / 8) & mask) << (i % 32);
  }
  return blocks;
}

/**
 * Mengonversi array buffer integer 32-bit ke representasi heksadesimal 32 karakter.
 */
function binaryBlocksToHex(blocks: number[]): string {
  const hexChars = '0123456789abcdef';
  let hexOutput = '';

  for (let i = 0; i < blocks.length * 4; i++) {
    const byteIndex = blocks[i >> 2];
    const shift = (i % 4) * 8;
    hexOutput +=
      hexChars.charAt((byteIndex >> (shift + 4)) & 0x0f) +
      hexChars.charAt((byteIndex >> shift) & 0x0f);
  }
  return hexOutput;
}

/**
 * Inti perhitungan blok MD5 dengan padding dan konstanta sine.
 */
function computeMD5Blocks(blocks: number[], lengthInBits: number): number[] {
  blocks[lengthInBits >> 5] |= 0x80 << (lengthInBits % 32);
  blocks[(((lengthInBits + 64) >>> 9) << 4) + 14] = lengthInBits;

  let a = 1732584193;
  let b = -271733879;
  let c = -1732584194;
  let d = 271733878;

  for (let i = 0; i < blocks.length; i += 16) {
    const prevA = a;
    const prevB = b;
    const prevC = c;
    const prevD = d;

    // Ronde 1 (F)
    a = roundF(a, b, c, d, blocks[i], 7, -680876936);
    d = roundF(d, a, b, c, blocks[i + 1], 12, -389564586);
    c = roundF(c, d, a, b, blocks[i + 2], 17, 606105819);
    b = roundF(b, c, d, a, blocks[i + 3], 22, -1044525330);
    a = roundF(a, b, c, d, blocks[i + 4], 7, -176418897);
    d = roundF(d, a, b, c, blocks[i + 5], 12, 1200080426);
    c = roundF(c, d, a, b, blocks[i + 6], 17, -1473231341);
    b = roundF(b, c, d, a, blocks[i + 7], 22, -45705983);
    a = roundF(a, b, c, d, blocks[i + 8], 7, 1770035416);
    d = roundF(d, a, b, c, blocks[i + 9], 12, -1958414417);
    c = roundF(c, d, a, b, blocks[i + 10], 17, -42063);
    b = roundF(b, c, d, a, blocks[i + 11], 22, -1990404162);
    a = roundF(a, b, c, d, blocks[i + 12], 7, 1804603682);
    d = roundF(d, a, b, c, blocks[i + 13], 12, -40341101);
    c = roundF(c, d, a, b, blocks[i + 14], 17, -1502002290);
    b = roundF(b, c, d, a, blocks[i + 15], 22, 1236535329);

    // Ronde 2 (G)
    a = roundG(a, b, c, d, blocks[i + 1], 5, -165796510);
    d = roundG(d, a, b, c, blocks[i + 6], 9, -1069501632);
    c = roundG(c, d, a, b, blocks[i + 11], 14, 643717713);
    b = roundG(b, c, d, a, blocks[i], 20, -373897302);
    a = roundG(a, b, c, d, blocks[i + 5], 5, -701558691);
    d = roundG(d, a, b, c, blocks[i + 10], 9, 38016083);
    c = roundG(c, d, a, b, blocks[i + 15], 14, -660478335);
    b = roundG(b, c, d, a, blocks[i + 4], 20, -405537848);
    a = roundG(a, b, c, d, blocks[i + 9], 5, 568446438);
    d = roundG(d, a, b, c, blocks[i + 14], 9, -1019803690);
    c = roundG(c, d, a, b, blocks[i + 3], 14, -187363961);
    b = roundG(b, c, d, a, blocks[i + 8], 20, 1163531501);
    a = roundG(a, b, c, d, blocks[i + 13], 5, -1444681467);
    d = roundG(d, a, b, c, blocks[i + 2], 9, -51403784);
    c = roundG(c, d, a, b, blocks[i + 7], 14, 1735328473);
    b = roundG(b, c, d, a, blocks[i + 12], 20, -1926607734);

    // Ronde 3 (H)
    a = roundH(a, b, c, d, blocks[i + 5], 4, -378558);
    d = roundH(d, a, b, c, blocks[i + 8], 11, -2022574463);
    c = roundH(c, d, a, b, blocks[i + 11], 16, 1839030562);
    b = roundH(b, c, d, a, blocks[i + 14], 23, -35309556);
    a = roundH(a, b, c, d, blocks[i + 1], 4, -1530992060);
    d = roundH(d, a, b, c, blocks[i + 4], 11, 1272893353);
    c = roundH(c, d, a, b, blocks[i + 7], 16, -155497632);
    b = roundH(b, c, d, a, blocks[i + 10], 23, -1094730640);
    a = roundH(a, b, c, d, blocks[i + 13], 4, 681279174);
    d = roundH(d, a, b, c, blocks[i], 11, -358537222);
    c = roundH(c, d, a, b, blocks[i + 3], 16, -722521979);
    b = roundH(b, c, d, a, blocks[i + 6], 23, 76029189);
    a = roundH(a, b, c, d, blocks[i + 9], 4, -640364487);
    d = roundH(d, a, b, c, blocks[i + 12], 11, -421815835);
    c = roundH(c, d, a, b, blocks[i + 15], 16, 530742520);
    b = roundH(b, c, d, a, blocks[i + 2], 23, -995338651);

    // Ronde 4 (I)
    a = roundI(a, b, c, d, blocks[i], 6, -198630844);
    d = roundI(d, a, b, c, blocks[i + 7], 10, 1126891415);
    c = roundI(c, d, a, b, blocks[i + 14], 15, -1416354905);
    b = roundI(b, c, d, a, blocks[i + 5], 21, -57434055);
    a = roundI(a, b, c, d, blocks[i + 12], 6, 1700485571);
    d = roundI(d, a, b, c, blocks[i + 3], 10, -1894986606);
    c = roundI(c, d, a, b, blocks[i + 10], 15, -1051523);
    b = roundI(b, c, d, a, blocks[i + 1], 21, -2054922799);
    a = roundI(a, b, c, d, blocks[i + 8], 6, 1873313359);
    d = roundI(d, a, b, c, blocks[i + 15], 10, -30611744);
    c = roundI(c, d, a, b, blocks[i + 6], 15, -1560198380);
    b = roundI(b, c, d, a, blocks[i + 13], 21, 1309151649);
    a = roundI(a, b, c, d, blocks[i + 4], 6, -145523070);
    d = roundI(d, a, b, c, blocks[i + 11], 10, -1120210379);
    c = roundI(c, d, a, b, blocks[i + 2], 15, 718787259);
    b = roundI(b, c, d, a, blocks[i + 9], 21, -343485551);

    a = add32(a, prevA);
    b = add32(b, prevB);
    c = add32(c, prevC);
    d = add32(d, prevD);
  }

  return [a, b, c, d];
}

/**
 * Menghitung nilai hash MD5 dari teks string yang diberikan.
 *
 * @param plainText - Teks mentah yang akan di-hash
 * @returns 32 karakter hexadecimal hash string (huruf kecil)
 */
export function hashMD5(plainText: string): string {
  // Normalisasi encoding UTF-8
  const utf8String = unescape(encodeURIComponent(plainText));
  const blocks = stringToBinaryBlocks(utf8String);
  const resultBlocks = computeMD5Blocks(blocks, utf8String.length * 8);
  return binaryBlocksToHex(resultBlocks);
}
