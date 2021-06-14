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

  function Banner(props) {
    if (!props.text) {
      return null;
    }
    return e("p", { className: "err" }, props.text);
  }

  function areaOptions(areas) {
    return areas.map(function (area) {
      return e("option", { key: area, value: area }, area);
    });
  }

  function TripList(props) {
    if (!props.trips.length) {
      return e("p", { className: "empty" }, props.empty);
    }
    return e("div", { className: "list" }, props.trips.map(function (trip) {
      return e("article", { className: "item", key: trip.id },
        e("div", { className: "item-top" },
          e("strong", null, trip.from + " to " + trip.to),
          e("span", { className: "pill " + trip.status }, trip.status)
        ),
        e("p", { className: "meta" },
          "Rider " + trip.riderName + (trip.driverName ? " · " + trip.driverName : "")
        ),
        props.action ? props.action(trip) : null
      );
    }));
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
      e("div", { className: "panel-head" },
        e("h2", null, "Rider"),
        e("button", { type: "button", className: "btn btn-link", onClick: props.onHome }, "Home")
      ),
      e(Banner, { text: err }),
      profile ? null : e("form", { onSubmit: saveRider },
        e("label", { className: "field" }, "Name",
          e("input", {
            className: "form-control",
            value: name,
            onChange: function (event) { setName(event.target.value); }
          })
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Continue")
      ),
      profile ? e("form", { onSubmit: ask },
        e("p", { className: "who" }, profile.name),
        e("label", { className: "field" }, "Pickup",
          e("select", {
            className: "form-control",
            value: from,
            onChange: function (event) { setFrom(event.target.value); }
          }, areaOptions(props.areas))
        ),
        e("label", { className: "field" }, "Dropoff",
          e("select", {
            className: "form-control",
            value: to,
            onChange: function (event) { setTo(event.target.value); }
          }, areaOptions(props.areas))
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Ask for a taxi")
      ) : null,
      profile ? e(TripList, { trips: trips, empty: "No trips yet." }) : null
    );
  }

  function Driver(props) {
    var profileState = React.useState(readProfile("taxi.driver"));
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState(profile ? profile.name : "");
    var name = nameState[0];
    var setName = nameState[1];
    var carState = React.useState(profile ? profile.car : "");
    var car = carState[0];
    var setCar = carState[1];
    var areaState = React.useState(profile ? profile.area : "");
    var area = areaState[0];
    var setArea = areaState[1];
    var tripsState = React.useState([]);
    var trips = tripsState[0];
    var setTrips = tripsState[1];
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    React.useEffect(function () {
      if (!area && props.areas.length) {
        setArea(props.areas[0]);
      }
    }, [props.areas]);

    function loadTrips(id) {
      return api("/api/trips?driver=" + encodeURIComponent(id)).then(function (res) {
        if (res.ok) {
          setTrips(res.data.trips || []);
        }
      });
    }

    React.useEffect(function () {
      if (!profile) {
        return undefined;
      }
      var stop = false;
      function load() {
        api("/api/trips?driver=" + encodeURIComponent(profile.id)).then(function (res) {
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
    }, [profile ? profile.id : "", profile ? profile.online : false]);

    function saveDriver(event) {
      event.preventDefault();
      post("/api/drivers", { name: name, car: car, area: area }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad driver");
          return;
        }
        writeProfile("taxi.driver", res.data);
        setProfile(res.data);
        setErr("");
      });
    }

    function toggle() {
      post("/api/drivers/online", { id: profile.id, online: !profile.online }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "offline");
          return;
        }
        writeProfile("taxi.driver", res.data);
        setProfile(res.data);
        setErr("");
        loadTrips(res.data.id);
      });
    }

    function accept(trip) {
      post("/api/trips/accept", { tripId: trip.id, driverId: profile.id }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "taken");
          return;
        }
        setErr("");
        loadTrips(profile.id);
      });
    }

    function finish(trip) {
      post("/api/trips/finish", { tripId: trip.id, driverId: profile.id }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "not yours");
          return;
        }
        setErr("");
        loadTrips(profile.id);
      });
    }

    return e("section", { className: "panel" },
      e("div", { className: "panel-head" },
        e("h2", null, "Driver"),
        e("button", { type: "button", className: "btn btn-link", onClick: props.onHome }, "Home")
      ),
      e(Banner, { text: err }),
      profile ? null : e("form", { onSubmit: saveDriver },
        e("label", { className: "field" }, "Name",
          e("input", { className: "form-control", value: name, onChange: function (event) { setName(event.target.value); } })
        ),
        e("label", { className: "field" }, "Car",
          e("input", { className: "form-control", value: car, onChange: function (event) { setCar(event.target.value); } })
        ),
        e("label", { className: "field" }, "Area",
          e("select", { className: "form-control", value: area, onChange: function (event) { setArea(event.target.value); } }, areaOptions(props.areas))
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Continue")
      ),
      profile ? e("div", null,
        e("p", { className: "who" }, profile.name + " · " + profile.car + " · " + profile.area),
        e("button", { type: "button", className: "btn btn-primary", onClick: toggle }, profile.online ? "Go offline" : "Go online"),
        e(TripList, {
          trips: trips,
          empty: profile.online ? "No trips in this area." : "Go online to see trips.",
          action: function (trip) {
            if (trip.status === "open") {
              return e("div", { className: "row-actions" },
                e("button", { type: "button", className: "btn btn-outline-primary btn-sm", onClick: function () { accept(trip); } }, "Accept")
              );
            }
            if (trip.status === "accepted" && trip.driverId === profile.id) {
              return e("div", { className: "row-actions" },
                e("button", { type: "button", className: "btn btn-outline-primary btn-sm", onClick: function () { finish(trip); } }, "Finish")
              );
            }
            return null;
          }
        })
      ) : null
    );
  }

  function Home(props) {
    return e("section", { className: "home" },
      e("h1", null, "Find a taxi"),
      e("p", { className: "lead" }, "A rider asks for a trip. A driver who is online in that pickup area can take it."),
      e("div", { className: "choices" },
        e("button", { type: "button", className: "choice", onClick: function () { props.onPick("rider"); } },
          e("strong", null, "I need a taxi"),
          e("span", null, "Choose a pickup and a dropoff.")
        ),
        e("button", { type: "button", className: "choice", onClick: function () { props.onPick("driver"); } },
          e("strong", null, "I drive"),
          e("span", null, "Go online in one area and accept a trip.")
        )
      )
    );
  }

  function App() {
    var viewState = React.useState("home");
    var view = viewState[0];
    var setView = viewState[1];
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
    var body = e(Home, { onPick: setView });
    if (view === "rider") {
      body = e(Rider, { areas: areas, onHome: function () { setView("home"); } });
    } else if (view === "driver") {
      body = e(Driver, { areas: areas, onHome: function () { setView("home"); } });
    }
    return e("div", null,
      e("header", { className: "top" },
        e("div", { className: "wrap top-inner" },
          e("span", { className: "brand" }, "Taxi"),
          e("span", { className: "local" }, "This computer only")
        )
      ),
      e("main", { className: "wrap" }, body)
    );
  }

  ReactDOM.render(e(App), document.getElementById("root"));
})();
