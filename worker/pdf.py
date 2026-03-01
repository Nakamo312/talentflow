from io import BytesIO

from docx import Document
from fpdf import FPDF

from config import (
    C_ACCENT,
    C_BG,
    C_BG_RAISED,
    C_BORDER,
    C_DANGER,
    C_TEXT,
    C_TEXT_DIM,
    C_TEXT_MUTED,
    C_WHITE,
)


class TalentFlowPDF(FPDF):

    def header(self):
        self.set_fill_color(*C_BG)
        self.rect(0, 0, self.w, self.h, "F")

        self.set_draw_color(*C_ACCENT)
        self.set_line_width(0.5)
        m, s = 10, 14
        self.line(m, m, m + s, m)
        self.line(m, m, m, m + s)
        self.line(self.w - m, self.h - m, self.w - m - s, self.h - m)
        self.line(self.w - m, self.h - m, self.w - m, self.h - m - s)

    def footer(self):
        self.set_y(-22)
        self.set_draw_color(*C_BORDER)
        self.set_line_width(0.3)
        self.line(self.l_margin, self.get_y(), self.w - self.r_margin, self.get_y())
        self.ln(5)
        self.set_font("Courier", "", 6.5)
        self.set_text_color(*C_TEXT_DIM)
        self.cell(0, 4, "2026 TalentFlow Security  |  CONFIDENTIAL", align="C")


def _draw_horizontal_rule(pdf):
    pdf.set_draw_color(*C_BORDER)
    pdf.set_line_width(0.3)
    y = pdf.get_y()
    pdf.line(pdf.l_margin, y, pdf.w - pdf.r_margin, y)
    pdf.ln(3)


def _draw_section_label(pdf, text):
    pdf.set_font("Courier", "", 8)
    pdf.set_text_color(*C_ACCENT)
    pdf.cell(0, 5, f"[ {text.upper()} ]", new_x="LMARGIN", new_y="NEXT")
    pdf.ln(4)


def _render_docx(pdf, docx_bytes):
    try:
        doc = Document(BytesIO(docx_bytes))
    except Exception:
        pdf.set_text_color(*C_DANGER)
        pdf.set_font("Courier", "", 9)
        pdf.cell(0, 8, "> Failed to parse document", new_x="LMARGIN", new_y="NEXT")
        return

    for para in doc.paragraphs:
        text = para.text.strip()
        if not text:
            pdf.ln(3)
            continue

        style_name = para.style.name if para.style else ""
        if style_name.startswith("Heading"):
            size = 13 if "1" in style_name else 11
            pdf.set_font("Helvetica", "B", size)
            pdf.set_text_color(*C_WHITE)
            pdf.multi_cell(0, 7, text, new_x="LMARGIN", new_y="NEXT")
            pdf.ln(2)
        else:
            pdf.set_font("Helvetica", "", 9.5)
            pdf.set_text_color(*C_TEXT)
            pdf.multi_cell(0, 5, text, new_x="LMARGIN", new_y="NEXT")
            pdf.ln(1)


def generate_pdf(user_id, applicant, cv_data):
    pdf = TalentFlowPDF()
    pdf.set_margins(20, 28, 20)
    pdf.set_auto_page_break(auto=True, margin=28)
    pdf.add_page()

    content_w = pdf.w - pdf.l_margin - pdf.r_margin

    pdf.set_font("Courier", "", 8)
    pdf.set_text_color(*C_TEXT_MUTED)
    pdf.cell(0, 5, "// TALENTFLOW SECURITY", new_x="LMARGIN", new_y="NEXT")
    pdf.ln(3)
    _draw_horizontal_rule(pdf)
    pdf.ln(2)

    pdf.set_font("Helvetica", "B", 22)
    pdf.set_text_color(*C_WHITE)
    pdf.cell(0, 12, "Applicant Report", new_x="LMARGIN", new_y="NEXT")
    pdf.ln(8)

    _draw_section_label(pdf, "Candidate Information")

    fields = [
        ("ID", str(user_id)),
        ("Full Name", applicant["full_name"]),
        ("Email", applicant["email"]),
        ("Phone", applicant["phone"]),
        ("Position", applicant["position"]),
        ("CV Filename", applicant["cv_filename"]),
    ]

    label_w = 45
    value_w = content_w - label_w
    row_h = 9

    pdf.set_draw_color(*C_BORDER)
    pdf.set_line_width(0.2)

    for label, value in fields:
        pdf.set_fill_color(*C_BG_RAISED)
        pdf.set_text_color(*C_TEXT_MUTED)
        pdf.set_font("Courier", "", 8.5)
        pdf.cell(label_w, row_h, f"  {label}", border=1, fill=True)

        pdf.set_fill_color(*C_BG)
        pdf.set_text_color(*C_WHITE)
        pdf.set_font("Helvetica", "", 9.5)
        pdf.cell(value_w, row_h, f"  {value}", border=1, fill=True, new_x="LMARGIN", new_y="NEXT")

    pdf.ln(12)

    _draw_section_label(pdf, "CV Document")

    if cv_data is None:
        pdf.set_text_color(*C_DANGER)
        pdf.set_font("Courier", "", 9)
        pdf.cell(0, 8, "> File not found", new_x="LMARGIN", new_y="NEXT")
    else:
        _render_docx(pdf, cv_data)

    return pdf.output()
