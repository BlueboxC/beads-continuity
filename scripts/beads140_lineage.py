"""Ledger projection for an isolated ordinary Beads Continuity 1.4.0 rehearsal."""


# The entries refer to the unchanged fork SQL and the byte-exact upstream
# v1.4.0 SQL, respectively. Version numbers alone cannot distinguish them.
COLLISIONS = {
    "schema_migrations": {
        67: ("d4ee535844577684e3160face48befc34fa3dee0e671edf455a4b08b9b29a53e",
             "3e847922cb99c19d35dfcb7f76ee0aad0c956e7c11dffb575af1c601eadd7b6e"),
        68: ("ab321fe87f8059203f72e78dfb15218c99c4349159a0f996476d9f2c3a0b627c",
             "906e5eeda82f31d983b4d85bdec7ff1470c365f2b50605113075689c51eebe94"),
    },
    "ignored_schema_migrations": {
        27: ("382a6a326e82e2ffc84ac6dc378b7ff65967882836b92ae73bfb42cfc7ec5663",
             "59bf3bea7ab1b7a5be03816dec7f3e57c082d5564e6691b4405d1b73b0ad90c9"),
        28: ("7557d948a2eb1e30fa8f5eba17eb9353a5b7bca928ae1b9ad839a5d06eb0a01e",
             "c1b9ef1e7a51de8e62ba01b171f93159b2e89af1b747e5595618e668c239eff0"),
    },
}


def fork_archive(table):
    return "beads_compat_fork_" + table


def release_projection(tables, ledgers):
    """Return SQL for a restored ordinary candidate, after validating both lanes.

    The caller owns an isolated native restore and its matched rollback. No SQL
    has been executed when this function rejects an unknown lineage.
    """
    tables = {name.casefold() for name in tables}
    if any(name.startswith("graph_preview_") for name in tables):
        raise ValueError("Preview3 uses its own format and cannot use the ordinary release projection")
    for table, collisions in COLLISIONS.items():
        if table not in tables:
            raise ValueError(f"{table} is missing")
        if fork_archive(table) in tables:
            raise ValueError(f"{table} already has a fork ledger archive")
        versions = ledgers.get(table, {})
        if set(versions) != set(range(1, max(collisions) + 1)):
            raise ValueError(f"{table} does not have the expected complete fork cursor")
        for version, (fork_hash, _) in collisions.items():
            if versions[version] != fork_hash:
                raise ValueError(f"{table} version {version} does not contain the expected fork SQL")

    statements = []
    for table in COLLISIONS:
        archive = fork_archive(table)
        statements.extend([
            f"CREATE TABLE {archive} LIKE {table};",
            f"INSERT INTO {archive} SELECT * FROM {table};",
        ])
    for table, collisions in COLLISIONS.items():
        versions = ", ".join(str(version) for version in collisions)
        statements.append(f"DELETE FROM {table} WHERE version IN ({versions});")
    return "\n".join(statements)
