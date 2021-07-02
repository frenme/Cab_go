(function () {
  var e = React.createElement;
  var Cab = window.Cab;

  function Shell(props) {
    return e("div", { className: "app" },
      e("aside", { className: "side" },
        e("button", { type: "button", className: "brand", onClick: props.onHome }, "Taxi"),
        e("p", { className: "brand-note" }, "Night desk"),
        e("nav", null,
          e("button", {
            type: "button",
            className: props.view === "rider" ? "nav on" : "nav",
            onClick: function () { props.onPick("rider"); }
          }, "Rider"),
          e("button", {
            type: "button",
            className: props.view === "driver" ? "nav on" : "nav",
            onClick: function () { props.onPick("driver"); }
          }, "Driver")
        ),
        e("p", { className: "side-foot" }, "This computer only")
      ),
      e("main", { className: "stage" },
        e("div", { className: "stage-inner" }, props.children)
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
    var boardState = React.useState([]);
    var board = boardState[0];
    var setBoard = boardState[1];

    React.useEffect(function () {
      Cab.api("/api/areas").then(function (res) {
        if (res.ok) {
          setAreas(res.data.areas || []);
        }
      });
    }, []);

    React.useEffect(function () {
      var stop = false;
      function load() {
        Cab.api("/api/board").then(function (res) {
          if (!stop && res.ok) {
            setBoard(res.data.areas || []);
          }
        });
      }
      load();
      var timer = setInterval(load, 2000);
      return function () {
        stop = true;
        clearInterval(timer);
      };
    }, []);

    var body = e(Cab.Home, { board: board, onPick: setView });
    if (view === "rider" && Cab.Rider) {
      body = e(Cab.Rider, { areas: areas, onHome: function () { setView("home"); } });
    } else if (view === "driver" && Cab.Driver) {
      body = e(Cab.Driver, { areas: areas, onHome: function () { setView("home"); } });
    }

    return e(Shell, {
      view: view,
      onHome: function () { setView("home"); },
      onPick: setView
    }, body);
  }

  ReactDOM.render(e(App), document.getElementById("root"));
})();
