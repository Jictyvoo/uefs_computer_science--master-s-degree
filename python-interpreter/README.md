# Python Docker Interpreter

A Docker-based Python interpreter for use with PyCharm.

## Setup in PyCharm

1. **Build the image** (optional - PyCharm can do this automatically):
   ```bash
   docker build -t mestrado-python -f Containerfile .
   ```

2. In PyCharm, go to **Settings → Project → Python Interpreter**.
3. Click the gear icon → **Add Interpreter → On Docker**.
4. Select **New** and point to this `Containerfile`, or choose **Existing** if you already built the image.
5. Set the Python path to `/usr/local/bin/python`.

## Included packages

| Package      | Purpose                   |
|--------------|---------------------------|
| pandas       | Data manipulation         |
| numpy        | Numerical computing       |
| matplotlib   | Plotting                  |
| seaborn      | Statistical visualization |
| scikit-learn | Machine learning          |
| jupyter      | Notebooks                 |
