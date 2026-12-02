// sheetconv: wandelt Tabellen zwischen XLSX und dem internen Format des Tabelleneditors um.
//
// Aufruf (Eingabe immer auf stdin, Ergebnis auf stdout, Meldungen auf stderr):
//   sheetconv import <name> <locale> <zeitzone>   XLSX zu internem Format
//   sheetconv export                              internes Format zu XLSX
//   sheetconv new <name> <locale> <zeitzone>      leere Tabelle als XLSX
//   sheetconv check                               meldet "ok", wenn das Programm läuft
//
// Nur über die öffentliche Schnittstelle der Bibliothek, ohne eigene Änderungen daran.

use std::io::{Cursor, Read, Write};
use std::process::ExitCode;

use ironcalc::export::save_xlsx_to_writer;
use ironcalc::import::load_from_xlsx_bytes;
use ironcalc_base::Model;

// Obergrenze der Eingabe, damit eine fehlerhafte Datei den Speicher nicht füllt.
const MAX_INPUT: u64 = 200 * 1024 * 1024;

fn read_stdin() -> Result<Vec<u8>, String> {
    let mut buf = Vec::new();
    std::io::stdin()
        .take(MAX_INPUT + 1)
        .read_to_end(&mut buf)
        .map_err(|e| format!("read: {e}"))?;
    if buf.len() as u64 > MAX_INPUT {
        return Err("input too large".to_string());
    }
    Ok(buf)
}

fn write_stdout(data: &[u8]) -> Result<(), String> {
    let mut out = std::io::stdout().lock();
    out.write_all(data).map_err(|e| format!("write: {e}"))?;
    out.flush().map_err(|e| format!("write: {e}"))
}

fn to_xlsx(model: &Model) -> Result<Vec<u8>, String> {
    let cursor = save_xlsx_to_writer(model, Cursor::new(Vec::new())).map_err(|e| e.to_string())?;
    Ok(cursor.into_inner())
}

fn run(args: &[String]) -> Result<(), String> {
    match args.first().map(String::as_str) {
        Some("import") if args.len() == 4 => {
            let data = read_stdin()?;
            let workbook =
                load_from_xlsx_bytes(&data, &args[1], &args[2], &args[3]).map_err(|e| e.to_string())?;
            let model = Model::from_workbook(workbook, "en")?;
            write_stdout(&model.to_bytes())
        }
        Some("export") if args.len() == 1 => {
            let data = read_stdin()?;
            let model = Model::from_bytes(&data, "en")?;
            write_stdout(&to_xlsx(&model)?)
        }
        Some("new") if args.len() == 4 => {
            let model = Model::new_empty(&args[1], &args[2], &args[3], "en")?;
            write_stdout(&to_xlsx(&model)?)
        }
        Some("check") if args.len() == 1 => write_stdout(b"ok\n"),
        _ => Err("usage: sheetconv import|export|new|check".to_string()),
    }
}

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match run(&args) {
        Ok(()) => ExitCode::SUCCESS,
        Err(e) => {
            let _ = writeln!(std::io::stderr(), "sheetconv: {e}");
            ExitCode::FAILURE
        }
    }
}
