Name:       cambiord
Version:    0.1.0
Release:    1%{?dist}
Summary:    Currency exchange for the Dominican Republic

License:    Apache-2.0
URL:        https://github.com/Xhand98/cambiord
Source0:    %{url}/archive/refs/tags/v%{version}.tar.gz

BuildRequires: golang

%description
Currency exchange I made that uses Banreservas (bank I use) as the rate for converting,
mainly made for my own use.

%prep
%autosetup -n cambiord-%{version}

%build
go build -buildmode=exe -o cambiord .

%install
install -Dpm755 cambiord %{buildroot}%{_bindir}/cambiord

%files
%{_bindir}/cambiord

%changelog
* Sun Dec 13 2026 Hendrick Herrera <hendrickherrera9@gmail.com> - 0.1.0-1
- Initial RPM release
