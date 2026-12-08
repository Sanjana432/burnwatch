export default {
  "controls": [
    {
      "name": "scenario",
      "label": "Traffic trace",
      "value": "fault",
      "options": [
        [
          "fault",
          "Sustained fault"
        ],
        [
          "spike",
          "One-minute spike"
        ],
        [
          "missing",
          "Missing metric bucket"
        ],
        [
          "quiet",
          "Steady traffic"
        ]
      ]
    },
    {
      "name": "objective",
      "label": "Objective in basis points",
      "value": 9990,
      "min": 9000,
      "max": 9999,
      "step": 1
    }
  ],
  "view": "wide",
  "chart": "bars",
  "download": "burn-evidence"
};
