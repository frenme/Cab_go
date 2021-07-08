(function () {
  var e = React.createElement;
  var Cab = window.Cab;

  function options(areas) {
    return (areas || []).map(function (area) {
      return e("option", { key: area, value: area }, area);
    });
  }

  function buttonFor(trip, profile, run) {
    if (trip.status === "open") {
      return e("button", { type: "button", className: "btn amber small", onClick: function () { run("/api/trips/accept", trip); } }, "Accept");
    }
    if (trip.driverId !== profile.id) {
      return null;
    }
    if (trip.status === "accepted") {
      return e("button", { type: "button", className: "btn amber small", onClick: function () { run("/api/trips/arrive", trip); } }, "I am here");
    }
    if (trip.status === "arrived") {
      return e("button", { type: "button", className: "btn amber small", onClick: function () { run("/api/trips/start", trip); } }, "Start the trip");
    }
    if (trip.status === "riding") {
      return e("button", { type: "button", className: "btn amber small", onClick: function () { run("/api/trips/finish", trip); } }, "Finish");
    }
    return null;
  }

  Cab.Driver = function (props) {
    var saved = Cab.readProfile("taxi.driver");
    var profileState = React.useState(saved);
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState("");
    var name = nameState[0];
    var setName = nameState[1];
    var carState = React.useState("");
    var car = carState[0];
    var setCar = carState[1];
    var plateState = React.useState("");
    var plate = plateState[0];
    var setPlate = plateState[1];
    var areaState = React.useState(saved && saved.area ? saved.area : "");
    var area = areaState[0];
    var setArea = areaState[1];
    var tripsState = React.useState([]);
    var trips = tripsState[0];
    var setTrips = tripsState[1];
    var deskState = React.useState({ earned: 0, done: 0, active: 0 });
    var desk = deskState[0];
    var setDesk = deskState[1];
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    React.useEffect(function () {
      if (!area && props.areas && props.areas.length) {
        setArea(props.areas[0]);
      }
    }, [props.areas]);

    function refresh() {
      if (!profile) {
        return;
      }
      Cab.api("/api/trips?driver=" + encodeURIComponent(profile.id)).then(function (res) {
        if (res.ok) {
          setTrips(res.data.trips || []);
        }
      });
      Cab.api("/api/desk?driver=" + encodeURIComponent(profile.id)).then(function (res) {
        if (res.ok) {
          setDesk(res.data);
        }
      });
    }

    React.useEffect(function () {
      if (!profile) {
        return undefined;
      }
      var stop = false;
      function load() {
        if (!stop) {
          refresh();
        }
      }
      load();
      var timer = setInterval(load, 2000);
      return function () {
        stop = true;
        clearInterval(timer);
      };
    }, [profile ? profile.id : "", profile ? profile.online : false, profile ? profile.area : ""]);

    function saveDriver(event) {
      event.preventDefault();
      Cab.post("/api/drivers", { name: name, car: car, plate: plate, area: area }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad driver");
          return;
        }
        Cab.writeProfile("taxi.driver", res.data);
        setProfile(res.data);
        setErr("");
      });
    }

    function toggle() {
      Cab.post("/api/drivers/online", { id: profile.id, online: !profile.online }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "offline");
          return;
        }
        Cab.writeProfile("taxi.driver", res.data);
        setProfile(res.data);
        setErr("");
        refresh();
      });
    }

    function run(path, trip) {
      Cab.post(path, { tripId: trip.id, driverId: profile.id }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "not yours");
          return;
        }
        setErr("");
        refresh();
      });
    }

    function moveArea(event) {
      event.preventDefault();
      Cab.post("/api/drivers/area", { id: profile.id, area: area }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad area");
          return;
        }
        Cab.writeProfile("taxi.driver", res.data);
        setProfile(res.data);
        setArea(res.data.area);
        setErr("");
        refresh();
      });
    }

    function forget() {
      localStorage.removeItem("taxi.driver");
      setProfile(null);
      setTrips([]);
      setName("");
      setCar("");
      setPlate("");
    }

    var card = e("form", { className: "panel", onSubmit: saveDriver },
      e("p", { className: "kicker" }, "Driver"),
      e("h2", null, "Your car"),
      e(Cab.Field, { label: "Name" },
        e("input", { value: name, onChange: function (event) { setName(event.target.value); } })
      ),
      e(Cab.Field, { label: "Car" },
        e("input", { value: car, onChange: function (event) { setCar(event.target.value); } })
      ),
      e(Cab.Field, { label: "Plate" },
        e("input", { value: plate, placeholder: "AA 100", onChange: function (event) { setPlate(event.target.value); } })
      ),
      e(Cab.Field, { label: "Area" },
        e("select", { value: area, onChange: function (event) { setArea(event.target.value); } }, options(props.areas))
      ),
      e(Cab.Banner, { text: err }),
      e("button", { className: "btn amber block", type: "submit" }, "Continue")
    );
    if (profile) {
      card = e("section", { className: "panel" },
        e("div", { className: "slip-top" },
          e("p", { className: "kicker" }, "Driver"),
          e("button", { type: "button", className: "text-btn light", onClick: forget }, "Not me")
        ),
        e("h2", null, profile.name),
        e("p", { className: "quiet" }, [profile.car, profile.plate, profile.area].filter(Boolean).join(" · ")),
        e("div", { className: "earned" },
          e("span", null, "Earned"),
          e("strong", null, Cab.money(desk.earned))
        ),
        e("p", { className: "quiet" }, (desk.done || 0) + " finished · " + (desk.active || 0) + " active"),
        e("button", {
          type: "button",
          className: profile.online ? "lamp on" : "lamp",
          onClick: toggle
        }, profile.online ? "Online" : "Go online"),
        e("form", { onSubmit: moveArea },
          e(Cab.Field, { label: "Move area" },
            e("select", { value: area, onChange: function (event) { setArea(event.target.value); } }, options(props.areas))
          ),
          e("button", { className: "btn ghost small", type: "submit" }, "Move")
        ),
        e(Cab.Banner, { text: err })
      );
    }

    var empty = "Go online to see trips that start in your area.";
    if (profile && profile.online) {
      empty = "Nothing is waiting in " + profile.area + ".";
    }

    return e("div", { className: "desk" },
      card,
      e("section", null,
        e("h2", { className: "list-title" }, "Trips"),
        profile && trips.length ? e("div", { className: "list" }, trips.map(function (trip) {
          var action = buttonFor(trip, profile, run);
          return e(Cab.Slip, {
            key: trip.id,
            trip: trip,
            action: action ? e("div", { className: "row" }, action) : null
          });
        })) : e("div", { className: "empty" },
          e("strong", null, "No trips here"),
          e("p", null, empty)
        )
      )
    );
  };
})();
