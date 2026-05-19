package co.edu.unicauca.utilidades;

import java.io.BufferedReader;
import java.io.InputStreamReader;

public class UtilidadesConsola {

    public static int leerEntero() {
        String linea = "";
        int opcion = 0;
        boolean valido = false;
        do {
            try {
                BufferedReader br = new BufferedReader(new InputStreamReader(System.in));
                linea = br.readLine();
                opcion = Integer.parseInt(linea.trim());
                valido = true;
            } catch (Exception e) {
                System.out.print("Valor inválido, ingrese un número: ");
                valido = false;
            }
        } while (!valido);
        return opcion;
    }

    public static String leerCadena() {
        String linea = "";
        try {
            BufferedReader br = new BufferedReader(new InputStreamReader(System.in));
            linea = br.readLine();
            if (linea == null) linea = "";
        } catch (Exception e) {
            System.out.println("Error leyendo entrada: " + e.getMessage());
        }
        return linea.trim();
    }
}
