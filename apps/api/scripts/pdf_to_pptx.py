#!/usr/bin/env python3
"""
Convert PDF page images to PowerPoint presentation.
Each image becomes a full-slide in the presentation.

Usage: python3 pdf_to_pptx.py <image_dir> <output_path>
"""

import sys
import os
from glob import glob
from pptx import Presentation
from pptx.util import Inches, Emu

def create_pptx_from_images(image_dir: str, output_path: str) -> None:
    """Create a PowerPoint presentation from images."""

    # Find all images (sorted by name for correct page order)
    patterns = ['*.png', '*.jpg', '*.jpeg']
    images = []
    for pattern in patterns:
        images.extend(glob(os.path.join(image_dir, pattern)))

    images.sort()

    if not images:
        raise ValueError(f"No images found in {image_dir}")

    # Create presentation with widescreen aspect ratio (16:9)
    prs = Presentation()
    prs.slide_width = Inches(13.333)
    prs.slide_height = Inches(7.5)

    # Blank layout
    blank_layout = prs.slide_layouts[6]  # Blank layout

    for image_path in images:
        slide = prs.slides.add_slide(blank_layout)

        # Add image to fill the entire slide
        # Position at top-left corner, size to fill slide
        slide.shapes.add_picture(
            image_path,
            Inches(0),
            Inches(0),
            width=prs.slide_width,
            height=prs.slide_height
        )

    prs.save(output_path)
    print(f"Created {output_path} with {len(images)} slides")

if __name__ == "__main__":
    if len(sys.argv) != 3:
        print("Usage: python3 pdf_to_pptx.py <image_dir> <output_path>")
        sys.exit(1)

    image_dir = sys.argv[1]
    output_path = sys.argv[2]

    try:
        create_pptx_from_images(image_dir, output_path)
    except Exception as e:
        print(f"Error: {e}", file=sys.stderr)
        sys.exit(1)
