package sample

enum ParseOutcome {
    Ok(Value: string)
    Err(Reason: string)
    Skipped
}

fn summarize(o: ParseOutcome) -> string {
    match o {
        Ok(v)   => "ok:" + v.Value
        Err(r)  => "err:" + r.Reason
        Skipped => "skip"
    }
}
