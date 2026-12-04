//! The check served the way a compiled Gear could run: HTTP (the contract's JSON) or gRPC
//! (../proto/identifier.proto), on a Unix socket or a TCP address. Only country CN.
//! Usage: identifier-rs http|grpc unix:PATH|tcp:HOST:PORT

use axum::{Json, Router, routing::post, serve::ListenerExt};
use tokio_stream::StreamExt;
use identifier_rs::{BIRTH_DATE, CHARSET, CHECKSUM, EMPTY, LENGTH, REGION_CODE, check};
use serde::{Deserialize, Serialize};
use std::time::{SystemTime, UNIX_EPOCH};

mod pb {
    tonic::include_proto!("identifier.bench");
}

#[derive(Deserialize)]
struct Request {
    values: Vec<String>,
}

#[derive(Serialize)]
struct Response {
    results: Vec<PersonalId>,
}

#[derive(Serialize)]
struct PersonalId {
    value: String,
    valid: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    normalized: Option<String>,
    problems: Vec<&'static str>,
    #[serde(skip_serializing_if = "Option::is_none")]
    scheme: Option<&'static str>,
    #[serde(skip_serializing_if = "Option::is_none")]
    region_code: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    birth_date: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    gender: Option<&'static str>,
    #[serde(skip_serializing_if = "Option::is_none")]
    from_15_digits: Option<bool>,
}

// Contract order of ValueProblem.
const NAMES: [(u8, &str); 6] = [
    (EMPTY, "empty"),
    (LENGTH, "length"),
    (CHARSET, "charset"),
    (CHECKSUM, "checksum"),
    (BIRTH_DATE, "birth_date"),
    (REGION_CODE, "region_code"),
];

// Today as YYYYMMDD in UTC (days since the epoch to a civil date).
fn today() -> u32 {
    let days = (SystemTime::now().duration_since(UNIX_EPOCH).unwrap().as_secs() / 86400) as i64;
    let z = days + 719468;
    let era = z.div_euclid(146097);
    let doe = z - era * 146097;
    let yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = doy - (153 * mp + 2) / 5 + 1;
    let m = if mp < 10 { mp + 3 } else { mp - 9 };
    let y = yoe + era * 400 + if m <= 2 { 1 } else { 0 };
    (y * 10000 + m * 100 + d) as u32
}

fn result(value: &str, t: u32) -> PersonalId {
    let o = check(value.as_bytes(), t);
    let mut r = PersonalId {
        value: value.to_string(),
        valid: o.problems == 0,
        normalized: None,
        problems: NAMES.iter().filter(|(b, _)| o.problems & b != 0).map(|(_, n)| *n).collect(),
        scheme: None,
        region_code: None,
        birth_date: None,
        gender: None,
        from_15_digits: None,
    };
    if r.valid {
        let n = std::str::from_utf8(&o.normalized).unwrap();
        r.region_code = Some(n[..6].to_string());
        r.birth_date = Some(format!("{}-{}-{}", &n[6..10], &n[10..12], &n[12..14]));
        r.gender = Some(if o.gender == 1 { "male" } else { "female" });
        r.scheme = Some(if o.scheme == 2 { "cn_residence_permit" } else { "cn_resident_id" });
        r.from_15_digits = Some(o.from15 == 1);
        r.normalized = Some(n.to_string());
    }
    r
}

async fn personal_id(Json(req): Json<Request>) -> Json<Response> {
    let t = today();
    Json(Response { results: req.values.iter().map(|v| result(v, t)).collect() })
}

struct Grpc;

#[tonic::async_trait]
impl pb::personal_id_service_server::PersonalIdService for Grpc {
    async fn check(&self, req: tonic::Request<pb::CheckRequest>) -> Result<tonic::Response<pb::CheckResponse>, tonic::Status> {
        let t = today();
        let results = req
            .into_inner()
            .values
            .iter()
            .map(|v| {
                let r = result(v, t);
                pb::PersonalId {
                    value: r.value,
                    valid: r.valid,
                    normalized: r.normalized,
                    problems: r.problems.iter().map(|p| p.to_string()).collect(),
                    scheme: r.scheme.map(str::to_string),
                    region_code: r.region_code,
                    birth_date: r.birth_date,
                    gender: r.gender.map(str::to_string),
                    from_15_digits: r.from_15_digits,
                }
            })
            .collect();
        Ok(tonic::Response::new(pb::CheckResponse { results }))
    }
}

#[tokio::main]
async fn main() {
    let args: Vec<String> = std::env::args().collect();
    let (proto, addr) = match args.as_slice() {
        [_, p, a] => (p.as_str(), a.as_str()),
        _ => panic!("usage: identifier-rs http|grpc unix:PATH|tcp:HOST:PORT"),
    };
    let grpc = tonic::transport::Server::builder().add_service(pb::personal_id_service_server::PersonalIdServiceServer::new(Grpc));
    let http = Router::new().route("/personal-id/check", post(personal_id));
    if let Some(path) = addr.strip_prefix("unix:") {
        let _ = std::fs::remove_file(path);
        let listener = tokio::net::UnixListener::bind(path).unwrap();
        match proto {
            "http" => axum::serve(listener, http).await.unwrap(),
            _ => grpc.serve_with_incoming(tokio_stream::wrappers::UnixListenerStream::new(listener)).await.unwrap(),
        }
    } else {
        // Go's net/http and gRPC turn Nagle off on every connection; do the same.
        let listener = tokio::net::TcpListener::bind(addr.strip_prefix("tcp:").expect("unix: or tcp:")).await.unwrap();
        match proto {
            "http" => axum::serve(listener.tap_io(|tcp| tcp.set_nodelay(true).unwrap()), http).await.unwrap(),
            _ => {
                let conns = tokio_stream::wrappers::TcpListenerStream::new(listener).map(|c| {
                    c.inspect(|tcp| tcp.set_nodelay(true).unwrap())
                });
                grpc.serve_with_incoming(conns).await.unwrap()
            }
        }
    }
}
