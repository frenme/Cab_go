(function () {
  var e = React.createElement;

  function api(url, options) {
    return fetch(url, options).then(function (response) {
      return response.json().then(function (data) {
        return { ok: response.ok, data: data };
      }, function () {
        return { ok: false, data: { error: "bad response" } };
      });
    }, function () {
      return { ok: false, data: { error: "network" } };
    });
  }

  function post(url, body) {
    return api(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    });
  }

  function readProfile(key) {
    try {
      var raw = localStorage.getItem(key);
      return raw ? JSON.parse(raw) : null;
    } catch (err) {
      return null;
    }
  }

  function writeProfile(key, value) {
    localStorage.setItem(key, JSON.stringify(value));
  }

  function areaOptions(areas) {
    return areas.map(function (area) {
      return e("option", { key: area, value: area }, area);
    });
  }

  function Rider(props) {
    var profileState = React.useState(readProfile("taxi.rider"));
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState(profile ? profile.name : "");
    var name = nameState[0];
    var setName = nameState[1];
    var fromState = React.useState("");
    var from = fromState[0];
    var setFrom = fromState[1];
    var toState = React.useState("");
    var to = toState[0];
    var setTo = toState[1];
    var tripsState = React.useState([]);
    var trips = tripsState[0];
    var setTrips = tripsState[1];
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    React.useEffect(function () {
      if (!from && props.areas.length) {
        setFrom(props.areas[0]);
      }
      if (!to && props.areas.length > 1) {
        setTo(props.areas[1]);
      }
    }, [props.areas]);

    React.useEffect(function () {
      if (!profile) {
        return undefined;
      }
      var stop = false;
      function load() {
        api("/api/trips?rider=" + encodeURIComponent(profile.id)).then(function (res) {
          if (!stop && res.ok) {
            setTrips(res.data.trips || []);
          }
        });
      }
      load();
      var timer = setInterval(load, 2000);
      return function () {
        stop = true;
        clearInterval(timer);
      };
    }, [profile ? profile.id : ""]);

    function saveRider(event) {
      event.preventDefault();
      post("/api/riders", { name: name }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad name");
          return;
        }
        writeProfile("taxi.rider", res.data);
        setProfile(res.data);
        setErr("");
      });
    }

    function ask(event) {
      event.preventDefault();
      post("/api/trips", { riderId: profile.id, from: from, to: to }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad trip");
          return;
        }
        setErr("");
        setTrips(trips.concat([res.data]));
      });
    }

    return e("section", { className: "panel" },
      e("h2", null, "Rider"),
      err ? e("p", { className: "err" }, err) : null,
      profile ? null : e("form", { onSubmit: saveRider },
        e("label", { className: "field" }, "Name",
          e("input", { className: "form-control", value: name, onChange: function (event) { setName(event.target.value); } })
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Continue")
      ),
      profile ? e("form", { onSubmit: ask },
        e("p", { className: "who" }, profile.name),
        e("label", { className: "field" }, "Pickup",
          e("select", { className: "form-control", value: from, onChange: function (event) { setFrom(event.target.value); } }, areaOptions(props.areas))
        ),
        e("label", { className: "field" }, "Dropoff",
          e("select", { className: "form-control", value: to, onChange: function (event) { setTo(event.target.value); } }, areaOptions(props.areas))
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Ask for a taxi")
      ) : null,
      profile && !trips.length ? e("p", { className: "empty" }, "No trips yet.") : null,
      e("div", { className: "list" }, trips.map(function (trip) {
        return e("article", { className: "item", key: trip.id },
          e("strong", null, trip.from + " to " + trip.to),
          e("span", { className: "pill " + trip.status }, trip.status)
        );
      }))
    );
  }

  function App() {
    var areaState = React.useState([]);
    var areas = areaState[0];
    var setAreas = areaState[1];
    React.useEffect(function () {
      api("/api/areas").then(function (res) {
        if (res.ok) {
          setAreas(res.data.areas || []);
        }
      });
    }, []);
    return e("main", { className: "wrap" },
      e("h1", null, "Taxi"),
      e(Rider, { areas: areas })
    );
  }

  ReactDOM.render(e(App), document.getElementById("root"));
})();
