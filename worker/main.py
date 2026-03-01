import json
import time

import redis

from config import REDIS_HOST, REDIS_PORT
from db import fetch_applicant, wait_for_postgres
from ftp_client import download_cv, upload_pdf
from pdf import generate_pdf


def wait_for_redis():
    while True:
        try:
            r = redis.Redis(host=REDIS_HOST, port=REDIS_PORT)
            r.ping()
            break
        except (redis.ConnectionError, redis.exceptions.ConnectionError):
            time.sleep(2)


def process_job(raw_message):
    try:
        job = json.loads(raw_message)
    except json.JSONDecodeError:
        return

    user_id = job.get("user_id")
    filename = job.get("filename")
    cv_uuid = job.get("cv_uuid")
    if user_id is None or filename is None or cv_uuid is None:
        return

    applicant = fetch_applicant(user_id)
    if applicant is None:
        return

    cv_data = download_cv(filename)
    pdf_bytes = generate_pdf(user_id, applicant, cv_data)
    upload_pdf(cv_uuid, pdf_bytes)


def main():
    wait_for_redis()
    wait_for_postgres()

    r = redis.Redis(host=REDIS_HOST, port=REDIS_PORT)

    while True:
        result = r.blpop("jobs", timeout=0)
        if result:
            _, value = result
            process_job(value)


if __name__ == "__main__":
    main()
