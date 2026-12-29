# Price model audit

The deployed predictor uses the intercept and 581 coefficients exported from the original scikit-learn regression. It loads JSON and performs a deterministic sum. No serialized Python objects are loaded by the service. Category matching ignores case and preserves spaces. Images and sales are separate historical lookups.

## Reproduce the diagnostic

Use Python 3.12 with the predictor dependencies. Obtain [Cars.csv at cb8b384](https://github.com/AIexMayhem/Car-Estimator/blob/cb8b384/Cars.csv) separately. SHA-256 is `39468237b1443388fbb004e3a0816dc7c3cdfaeee4dbd89f4ce693915679e2df`.

```sh
python3 car_estimator_prediction_price/audit.py /path/to/Cars.csv
```

| Measurement | Result |
| --- | ---: |
| Rows | 953,474 |
| Evaluated before HTTP filtering | 868,713 |
| Unsupported model / make | 78,958 / 5,522 |
| Invalid numerical features / missing target | 278 / 3 |
| Nonpositive predictions | 126,138 |
| Median absolute percentage error | 43.65% |
| Within 20% of recorded price | 30.37% |

The diagnostic includes predictions clipped to zero to avoid hiding failures. The HTTP service declines those requests with 422. It also removes nonpositive points from the illustrative chart. A positive estimate alone gives no confidence guarantee.

The source CSV may overlap training data. Currency, distance units, collection method and market are unspecified. Median recorded price shifts from 24,289 in 2022 to 937 in 2023. Investigate units and sampling before retraining. For a market-facing release, validate the data license, use a dated holdout split by vehicle identity and report coverage and errors by make, age and price band.

The separate web application currently uses its own Python server and a different /car payload. To integrate it, update its client to send the named /prediction fields, render graph_img as base64 PNG, handle 400 and 422, and configure same-origin routing.
