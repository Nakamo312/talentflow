import time

import psycopg2

from config import PG_DSN


def wait_for_postgres():
    while True:
        try:
            conn = psycopg2.connect(PG_DSN)
            conn.close()
            break
        except psycopg2.OperationalError:
            time.sleep(2)


def fetch_applicant(user_id):
    conn = psycopg2.connect(PG_DSN)
    try:
        cur = conn.cursor()
        cur.execute(
            "SELECT full_name, email, phone, position, cv_filename "
            "FROM applicants WHERE id = %s",
            (user_id,),
        )
        row = cur.fetchone()
        if row is None:
            return None
        return {
            "full_name": row[0],
            "email": row[1],
            "phone": row[2],
            "position": row[3],
            "cv_filename": row[4],
        }
    finally:
        conn.close()
