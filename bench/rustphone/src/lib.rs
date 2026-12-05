//! Native measurement of the Rust candidates for the telephone number part (launchpad docs/platform/gears.md
//! section 2.3, step one), in the line format of devkit gearbench's bench/native.yaml: one `value <ns/value>
//! <cpu-ns/value> <B/value>` line per sample, `mem <bytes>` when GEARBENCH_MEM=1, and `cases <passed>/<total>`.
//! The answer for a case is the same string bench/compare/phone.go compares: the E.164, international, national
//! and RFC 3966 forms, the type and the region, or "invalid".

use std::alloc::{GlobalAlloc, Layout, System};
use std::sync::atomic::{AtomicUsize, Ordering::Relaxed};
use std::time::Instant;

pub struct Counting;

static ALLOCATED: AtomicUsize = AtomicUsize::new(0);
static LIVE: AtomicUsize = AtomicUsize::new(0);

// SAFETY: every call is passed on to the system allocator unchanged; only counters are added.
unsafe impl GlobalAlloc for Counting {
    unsafe fn alloc(&self, l: Layout) -> *mut u8 {
        ALLOCATED.fetch_add(l.size(), Relaxed);
        LIVE.fetch_add(l.size(), Relaxed);
        unsafe { System.alloc(l) }
    }
    unsafe fn dealloc(&self, p: *mut u8, l: Layout) {
        LIVE.fetch_sub(l.size(), Relaxed);
        unsafe { System.dealloc(p, l) }
    }
    unsafe fn realloc(&self, p: *mut u8, l: Layout, n: usize) -> *mut u8 {
        ALLOCATED.fetch_add(n, Relaxed);
        LIVE.fetch_add(n, Relaxed);
        LIVE.fetch_sub(l.size(), Relaxed);
        unsafe { System.realloc(p, l, n) }
    }
}

pub struct Case {
    pub country: Option<String>,
    pub value: String,
    pub want: String,
}

fn s(v: &serde_json::Value, k: &str) -> String {
    v.get(k).and_then(|x| x.as_str()).unwrap_or("").to_string()
}

pub fn answer(e164: &str, intl: &str, national: &str, rfc3966: &str, typ: &str, region: &str) -> String {
    [e164, intl, national, rfc3966, typ, region].join("|")
}

fn cases() -> Vec<Case> {
    let raw = std::fs::read_to_string("../../tests/cases/phone.json").expect("tests/cases/phone.json");
    let f: serde_json::Value = serde_json::from_str(&raw).expect("phone.json");
    f["cases"]
        .as_array()
        .expect("cases")
        .iter()
        .map(|c| Case {
            country: c["params"]["country"].as_str().map(str::to_string),
            value: s(c, "value"),
            want: if c["valid"].as_bool() == Some(true) {
                answer(&s(c, "normalized"), &s(c, "international"), &s(c, "national"), &s(c, "rfc3966"), &s(c, "type"), &s(c, "country"))
            } else {
                "invalid".to_string()
            },
        })
        .collect()
}

fn cpu_ns() -> u64 {
    // SAFETY: getrusage writes into the zeroed struct it is given.
    unsafe {
        let mut u: libc::rusage = std::mem::zeroed();
        libc::getrusage(libc::RUSAGE_SELF, &mut u);
        let t = |v: libc::timeval| v.tv_sec as u64 * 1_000_000_000 + v.tv_usec as u64 * 1000;
        t(u.ru_utime) + t(u.ru_stime)
    }
}

pub fn run(check: impl Fn(Option<&str>, &str) -> String) {
    let cs = cases();
    let mut passed = 0;
    for c in &cs {
        let got = check(c.country.as_deref(), &c.value);
        if got == c.want {
            passed += 1;
        } else {
            eprintln!("wrong {:?} {:?}: got {got}, want {}", c.country, c.value, c.want);
        }
    }
    let count: usize = std::env::var("GEARBENCH_COUNT").ok().and_then(|v| v.parse().ok()).unwrap_or(5);
    for c in &cs {
        std::hint::black_box(check(c.country.as_deref(), &c.value));
    }
    for _ in 0..count {
        let (mut n, a0, c0, t0) = (0u64, ALLOCATED.load(Relaxed), cpu_ns(), Instant::now());
        while t0.elapsed().as_millis() < 1000 {
            for c in &cs {
                std::hint::black_box(check(c.country.as_deref(), &c.value));
            }
            n += cs.len() as u64;
        }
        let (wall, cpu, alloc) = (t0.elapsed().as_nanos() as f64, (cpu_ns() - c0) as f64, (ALLOCATED.load(Relaxed) - a0) as f64);
        println!("value {:.1} {:.1} {:.1}", wall / n as f64, cpu / n as f64, alloc / n as f64);
    }
    if std::env::var("GEARBENCH_MEM").as_deref() == Ok("1") {
        drop(cs);
        println!("mem {}", LIVE.load(Relaxed));
    }
    println!("cases {}/{}", passed, cases().len());
}
