//! The Chinese resident ID check of identifier (ops/personal_id_cn.go) in Rust, with a C interface that
//! cgo and WebAssembly hosts call on a whole batch at once. bench/lang compares the ways to call it.

/// Problem bits, in the contract's order of ValueProblem.
pub const EMPTY: u8 = 1;
pub const LENGTH: u8 = 2;
pub const CHARSET: u8 = 4;
pub const CHECKSUM: u8 = 8;
pub const BIRTH_DATE: u8 = 16;
pub const REGION_CODE: u8 = 32;

/// One value's result. The birth date and region code are parts of `normalized`.
#[repr(C)]
#[derive(Clone, Copy, Default)]
pub struct Out {
    pub problems: u8,
    /// 1 male, 2 female; 0 when invalid.
    pub gender: u8,
    /// 1 resident ID, 2 residence permit; 0 when invalid.
    pub scheme: u8,
    pub from15: u8,
    pub normalized: [u8; 18],
}

const WEIGHTS: [u32; 17] = [7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2];
const CHECK: &[u8] = b"10X98765432";

fn check_char(body: &[u8]) -> u8 {
    let sum: u32 = body[..17].iter().zip(WEIGHTS).map(|(c, w)| (c - b'0') as u32 * w).sum();
    CHECK[(sum % 11) as usize]
}

// GB/T 2260 province-level codes, and 81-83 for residence permits.
fn province(code: &[u8]) -> bool {
    matches!(
        code,
        b"11" | b"12" | b"13" | b"14" | b"15" | b"21" | b"22" | b"23" | b"31" | b"32" | b"33" | b"34"
            | b"35" | b"36" | b"37" | b"41" | b"42" | b"43" | b"44" | b"45" | b"46" | b"50" | b"51"
            | b"52" | b"53" | b"54" | b"61" | b"62" | b"63" | b"64" | b"65" | b"71" | b"81" | b"82"
            | b"83"
    )
}

fn digits(s: &[u8]) -> bool {
    !s.is_empty() && s.iter().all(u8::is_ascii_digit)
}

fn num(s: &[u8]) -> u32 {
    s.iter().fold(0, |n, c| n * 10 + (c - b'0') as u32)
}

fn days_in_month(y: u32, m: u32) -> u32 {
    match m {
        4 | 6 | 9 | 11 => 30,
        2 if y % 4 == 0 && (y % 100 != 0 || y % 400 == 0) => 29,
        2 => 28,
        _ => 31,
    }
}

fn is_space(c: u8) -> bool {
    matches!(c, b' ' | b'\t' | b'\n' | b'\r' | 0x0b | 0x0c)
}

/// Checks one value; `today` is the current date as YYYYMMDD.
pub fn check(value: &[u8], today: u32) -> Out {
    let mut o = Out::default();
    let start = value.iter().position(|&c| !is_space(c)).unwrap_or(value.len());
    let end = value.iter().rposition(|&c| !is_space(c)).map_or(start, |i| i + 1);
    let v = &value[start..end];
    let upper = |c: u8| c.to_ascii_uppercase();
    if v.is_empty() {
        o.problems = EMPTY;
        return o;
    }
    if v.len() != 18 && v.len() != 15 {
        o.problems = LENGTH;
        return o;
    }
    if (v.len() == 15 && !digits(v)) || (v.len() == 18 && (!digits(&v[..17]) || !(v[17].is_ascii_digit() || upper(v[17]) == b'X'))) {
        o.problems = CHARSET;
        return o;
    }
    let from15 = v.len() == 15;
    let full = &mut o.normalized;
    if from15 {
        full[..6].copy_from_slice(&v[..6]);
        full[6..8].copy_from_slice(b"19");
        full[8..17].copy_from_slice(&v[6..]);
        full[17] = check_char(&full[..17]);
    } else {
        full.copy_from_slice(v);
        full[17] = upper(full[17]);
    }
    let mut p = 0;
    if !province(&full[..2]) {
        p |= REGION_CODE;
    }
    let (y, m, d) = (num(&full[6..10]), num(&full[10..12]), num(&full[12..14]));
    if m < 1 || m > 12 || d < 1 || d > days_in_month(y, m) || y < 1800 || y * 10000 + m * 100 + d > today {
        p |= BIRTH_DATE;
    }
    if !from15 && check_char(&full[..17]) != full[17] {
        p |= CHECKSUM;
    }
    o.problems = p;
    if p != 0 {
        o.normalized = [0; 18];
        return o;
    }
    o.gender = if (full[16] - b'0') % 2 == 1 { 1 } else { 2 };
    o.scheme = if matches!(&full[..2], b"81" | b"82" | b"83") { 2 } else { 1 };
    o.from15 = from15 as u8;
    o
}

/// Checks `n` values: value i is `input[offsets[i]..offsets[i+1]]`; results go to `out[0..n]`.
///
/// # Safety
/// `offsets` has n+1 entries, `input` covers `offsets[n]` bytes and `out` has room for n results.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn cn_check_batch(input: *const u8, offsets: *const u32, n: u32, today: u32, out: *mut Out) {
    let offsets = unsafe { core::slice::from_raw_parts(offsets, n as usize + 1) };
    let input = unsafe { core::slice::from_raw_parts(input, offsets[n as usize] as usize) };
    let out = unsafe { core::slice::from_raw_parts_mut(out, n as usize) };
    for i in 0..n as usize {
        out[i] = check(&input[offsets[i] as usize..offsets[i + 1] as usize], today);
    }
}

/// Memory for a WebAssembly host to write into; it is never freed, the host reuses it.
#[cfg(target_arch = "wasm32")]
#[unsafe(no_mangle)]
pub extern "C" fn alloc(size: u32) -> *mut u8 {
    let mut v = Vec::<u8>::with_capacity(size as usize);
    let p = v.as_mut_ptr();
    core::mem::forget(v);
    p
}
