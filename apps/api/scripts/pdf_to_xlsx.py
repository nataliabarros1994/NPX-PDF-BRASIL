#!/usr/bin/env python3
"""
Convert PDF page images to Excel workbook.
Each image is embedded in a separate sheet.

Usage: python3 pdf_to_xlsx.py <image_dir> <output_path>
"""

import sys
import os
from glob import glob
from openpyxl import Workbook
from openpyxl.drawing.image import Image as XLImage
from PIL import Image

def create_xlsx_from_images(image_dir: str, output_path: str) -> None:
    """Create an Excel workbook from PDF page images."""

    # Find all images (sorted by name for correct page order)
    patterns = ['*.png', '*.jpg', '*.jpeg']
    images = []
    for pattern in patterns:
        images.extend(glob(os.path.join(image_dir, pattern)))

    images.sort()

    if not images:
        raise ValueError(f"No images found in {image_dir}")

    # Create workbook
    wb = Workbook()

    # Remove default sheet if we have images
    if images:
        wb.remove(wb.active)

    for i, image_path in enumerate(images, 1):
        # Create sheet for each page
        sheet_name = f"Page {i}"
        ws = wb.create_sheet(title=sheet_name)

        # Get image dimensions for proper scaling
        with Image.open(image_path) as img:
            img_width, img_height = img.size

        # Add image to sheet
        xl_img = XLImage(image_path)

        # Scale image to reasonable size (max width ~800px for Excel viewing)
        max_width = 800
        if img_width > max_width:
            scale = max_width / img_width
            xl_img.width = int(img_width * scale)
            xl_img.height = int(img_height * scale)

        # Anchor image at cell A1
        ws.add_image(xl_img, 'A1')

        # Adjust column width and row height to accommodate image
        ws.column_dimensions['A'].width = xl_img.width / 7  # Approximate conversion

    wb.save(output_path)
    print(f"Created {output_path} with {len(images)} sheets")

if __name__ == "__main__":
    if len(sys.argv) != 3:
        print("Usage: python3 pdf_to_xlsx.py <image_dir> <output_path>")
        sys.exit(1)

    image_dir = sys.argv[1]
    output_path = sys.argv[2]

    try:
        create_xlsx_from_images(image_dir, output_path)
    except Exception as e:
        print(f"Error: {e}", file=sys.stderr)
        sys.exit(1)
