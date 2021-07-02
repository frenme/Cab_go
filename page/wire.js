(function () {
  var Cab = window.Cab = window.Cab || {};

  Cab.api = function (url, options) {
    return fetch(url, options).then(function (response) {
      return response.json().then(function (data) {
        return { ok: response.ok, data: data };
      }, function () {
        return { ok: false, data: { error: "bad response" } };
      });
    }, function () {
      return { ok: false, data: { error: "network" } };
    });
  };

  Cab.post = function (url, body) {
    return Cab.api(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    });
  };

  Cab.readProfile = function (key) {
    try {
      var raw = localStorage.getItem(key);
      return raw ? JSON.parse(raw) : null;
    } catch (err) {
      return null;
    }
  };

  Cab.writeProfile = function (key, value) {
    localStorage.setItem(key, JSON.stringify(value));
  };

  Cab.money = function (value) {
    return String(value || 0) + " EUR";
  };

  Cab.words = {
    open: "Waiting",
    accepted: "Coming",
    arrived: "Here",
    riding: "In the car",
    done: "Finished",
    cancelled: "Cancelled"
  };
})();
