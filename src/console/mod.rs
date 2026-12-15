mod prune_expired_tokens;

use laravel::schedule::{self, Schedule};

#[schedule::tasks]
fn schedule(schedule: &mut Schedule) {
    schedule.command("tokens:prune-expired").daily();
}
