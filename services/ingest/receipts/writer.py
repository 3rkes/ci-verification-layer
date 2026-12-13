"""Local-only SQLite fixture for already verified synthetic provider envelopes."""
import json
from pathlib import Path
import runpy

# Reuse the approved offline byte validator and its allowlisted projection.
CONTRACT = Path(__file__).resolve().parents[3] / "api/provider-events/test_contract.py"
project = runpy.run_path(str(CONTRACT))["receive"]


def initialize(connection):
    connection.execute("""
        CREATE TABLE receipts (
            provider TEXT NOT NULL, installation INTEGER NOT NULL,
            repository INTEGER NOT NULL, delivery TEXT NOT NULL,
            projection TEXT NOT NULL,
            PRIMARY KEY (provider, installation, repository, delivery)
        ) WITHOUT ROWID
    """)


def receive(connection, wire, authorized_scope):
    """Use a dedicated connection. Return a decision only after commit."""
    projected = {}
    decision = project(wire, authorized_scope, projected)
    if decision != "accepted":
        return decision
    (identity, value), = projected.items()
    projection = json.dumps(value)
    with connection:
        inserted = connection.execute("""
            INSERT INTO receipts VALUES (?, ?, ?, ?, ?)
            ON CONFLICT(provider, installation, repository, delivery) DO NOTHING
        """, (*identity, projection))
        if inserted.rowcount == 1:
            return "accepted"
        stored, = connection.execute("""
            SELECT projection FROM receipts
            WHERE provider=? AND installation=? AND repository=? AND delivery=?
        """, identity).fetchone()
        return "duplicate" if stored == projection else "conflict"
