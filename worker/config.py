import os

REDIS_HOST = os.environ.get("REDIS_HOST", "redis")
REDIS_PORT = int(os.environ.get("REDIS_PORT", "6379"))

PG_DSN = "host={} dbname={} user={} password={}".format(
    os.environ.get("POSTGRES_HOST", "postgres"),
    os.environ.get("POSTGRES_DB", "talentflow"),
    os.environ.get("POSTGRES_USER", "talentflow"),
    os.environ.get("POSTGRES_PASSWORD", "talentflow"),
)

FTP_HOST = os.environ.get("FTP_HOST", "ftp")
FTP_USER = os.environ.get("FTP_USER", "ftpuser")
FTP_PASS = os.environ.get("FTP_PASS", "ftppass")

C_BG = (5, 5, 5)
C_BG_RAISED = (12, 12, 12)
C_BORDER = (26, 26, 26)
C_TEXT = (212, 212, 212)
C_TEXT_MUTED = (85, 85, 85)
C_TEXT_DIM = (42, 42, 42)
C_ACCENT = (0, 229, 255)
C_WHITE = (240, 240, 240)
C_DANGER = (255, 51, 51)
