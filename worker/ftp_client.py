from ftplib import FTP
from io import BytesIO

from config import FTP_HOST, FTP_PASS, FTP_USER


def download_cv(filename):
    try:
        ftp = FTP()
        ftp.connect(FTP_HOST, 21, timeout=5)
        ftp.login(FTP_USER, FTP_PASS)
        buf = BytesIO()
        ftp.retrbinary(f"RETR {filename}", buf.write)
        ftp.quit()
        return buf.getvalue()
    except Exception:
        return None


def upload_pdf(cv_uuid, pdf_bytes):
    ftp = FTP()
    ftp.connect(FTP_HOST, 21, timeout=5)
    ftp.login(FTP_USER, FTP_PASS)
    ftp.storbinary(f"STOR {cv_uuid}.pdf", BytesIO(pdf_bytes))
    ftp.quit()
