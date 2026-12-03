CREATE TABLE IF NOT EXISTS comments (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				note_id INTEGER NOT NULL,
				user_id INTEGER NOT NULL,
				text TEXT NOT NULL,
				created TEXT NOT NULL DEFAULT (datetime('now'))
				FOREIGN KEY (note_id) REFERENCES notes(id)
				FOREIGN KEY (user_id) REFERENCES users(id)
			);