# Local provider receipts

From the repository root run both offline suites:

    python3 api/provider-events/test_contract.py -v
    python3 -B services/ingest/receipts/test_writer.py -v

The caller supplies already verified synthetic envelope bytes and an independently
authorized scope. The fixture reuses the #90 contract projection. Each writer owns
a SQLite connection to the same temporary local database. Its only durable output
is a receipt. The concurrency test uses four connections and a start barrier.
The acknowledgment test drops the reply after commit and retries on a new connection.
Authentication, transport, production persistence and runner evidence are outside
this fixture.
