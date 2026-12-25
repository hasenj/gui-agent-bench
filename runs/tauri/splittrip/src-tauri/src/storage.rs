use crate::models::TripData;
use crate::seed::seeded_trip;
use std::fs;
use std::path::Path;

pub fn load_or_seed(path: &Path) -> Result<TripData, String> {
    if path.exists() {
        let raw = fs::read_to_string(path)
            .map_err(|e| format!("Failed to read trip data at {}: {}", path.display(), e))?;
        let parsed: TripData = serde_json::from_str(&raw)
            .map_err(|e| format!("Failed to parse trip JSON at {}: {}", path.display(), e))?;
        Ok(parsed)
    } else {
        let data = seeded_trip();
        save_atomic(path, &data)?;
        Ok(data)
    }
}

pub fn save_atomic(path: &Path, data: &TripData) -> Result<(), String> {
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent)
            .map_err(|e| format!("Failed to create data directory {}: {}", parent.display(), e))?;
    }
    let serialized = serde_json::to_string_pretty(data)
        .map_err(|e| format!("Failed to serialize trip data: {}", e))?;

    let tmp_path = path.with_extension("json.tmp");
    fs::write(&tmp_path, serialized)
        .map_err(|e| format!("Failed to write temporary save file: {}", e))?;
    fs::rename(&tmp_path, path)
        .map_err(|e| format!("Failed to commit save file {}: {}", path.display(), e))?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::models::Participant;

    #[test]
    fn atomic_persistence_roundtrip() {
        let dir = std::env::temp_dir().join(format!(
            "splittrip_test_{}",
            std::process::id()
        ));
        let path = dir.join("splittrip-data.json");
        let _ = fs::remove_dir_all(&dir);

        let mut loaded = load_or_seed(&path).expect("should seed on first load");
        assert!(path.exists());
        assert_eq!(loaded.trip_name, "Kyoto Weekend");

        loaded.participants.push(Participant {
            id: "p5".into(),
            name: "Sora".into(),
        });
        save_atomic(&path, &loaded).expect("should save");

        let reloaded = load_or_seed(&path).expect("should reload persisted data");
        assert_eq!(reloaded.participants.len(), 5);
        assert_eq!(reloaded.participants[4].name, "Sora");

        let _ = fs::remove_dir_all(&dir);
    }
}
